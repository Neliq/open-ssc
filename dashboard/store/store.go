// Package store keeps the dashboard's catalog in SQLite, with product photos
// in a folder beside the database.
package store

import (
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"unicode"

	_ "modernc.org/sqlite" // pure-Go SQLite driver

	"openssc/catalog"
)

//go:embed schema.sql
var schema string

var (
	ErrNotFound         = errors.New("not found")
	ErrCategoryInUse    = errors.New("this category still has products")
	ErrDuplicateBarcode = errors.New("another product already has this barcode")
)

// fieldError is a ValidationError that also matches a sentinel with errors.Is.
type fieldError struct {
	ve       *catalog.ValidationError
	sentinel error
}

func (e fieldError) Error() string   { return e.ve.Error() }
func (e fieldError) Unwrap() []error { return []error{e.ve, e.sentinel} }

// Store is safe for concurrent use.
type Store struct {
	mu       sync.Mutex
	db       *sql.DB
	photoDir string
	version  int64
	onChange []func(int64)
}

// Open opens (or creates) the store in dir: dashboard.db and products/. An
// empty store is filled with the sample catalog.
func Open(dir string) (*Store, error) {
	photoDir := filepath.Join(dir, "products")
	if err := os.MkdirAll(photoDir, 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "dashboard.db")+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db, photoDir: photoDir}
	if err := s.init(); err != nil {
		db.Close()
		return nil, fmt.Errorf("store: %w", err)
	}
	return s, nil
}

func (s *Store) init() error {
	if _, err := s.db.Exec(schema); err != nil {
		return err
	}
	var v string
	err := s.db.QueryRow(`SELECT value FROM meta WHERE key = 'version'`).Scan(&v)
	if err == nil {
		s.version, err = strconv.ParseInt(v, 10, 64)
		return err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	return s.seed()
}

func (s *Store) seed() error {
	cat, photos := catalog.Seed()
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, c := range cat.Categories {
		if _, err := tx.Exec(`INSERT INTO categories (id, name, position) VALUES (?, ?, ?)`, c.ID, c.Name, c.Position); err != nil {
			return err
		}
	}
	for _, p := range cat.Products {
		image, err := s.PutPhoto(photos[p.Image])
		if err != nil {
			return fmt.Errorf("seed photo %s: %w", p.Image, err)
		}
		p.Image = image
		if err := insertProduct(tx, p); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT INTO meta (key, value) VALUES ('version', ?)`, cat.Version); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.version = cat.Version
	return nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// Version is the current catalog version.
func (s *Store) Version() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.version
}

// OnChange registers f to run, with the new version, after every committed
// change. f must not call back into the store's write methods.
func (s *Store) OnChange(f func(version int64)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onChange = append(s.onChange, f)
}

// Catalog returns categories and products in display order. With onlyOnSale
// it is what kiosks get; without, it is what the dashboard edits.
func (s *Store) Catalog(onlyOnSale bool) (catalog.Catalog, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cat := catalog.Catalog{Version: s.version, Categories: []catalog.Category{}, Products: []catalog.Product{}}
	var err error
	if cat.Categories, err = s.categories(); err != nil {
		return cat, err
	}
	q := `SELECT id, name, detail, category_id, price_cents, COALESCE(barcode, ''), image, on_sale, position FROM products`
	if onlyOnSale {
		q += ` WHERE on_sale = 1`
	}
	rows, err := s.db.Query(q + ` ORDER BY position, name`)
	if err != nil {
		return cat, err
	}
	defer rows.Close()
	for rows.Next() {
		var p catalog.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Detail, &p.CategoryID, &p.PriceCents, &p.Barcode, &p.Image, &p.OnSale, &p.Position); err != nil {
			return cat, err
		}
		cat.Products = append(cat.Products, p)
	}
	return cat, rows.Err()
}

func (s *Store) categories() ([]catalog.Category, error) {
	rows, err := s.db.Query(`SELECT id, name, position FROM categories ORDER BY position, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cats := []catalog.Category{}
	for rows.Next() {
		var c catalog.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Position); err != nil {
			return nil, err
		}
		cats = append(cats, c)
	}
	return cats, rows.Err()
}

// write runs fn in a transaction, bumps the version and notifies listeners.
func (s *Store) write(fn func(tx *sql.Tx) error) error {
	s.mu.Lock()
	tx, err := s.db.Begin()
	if err != nil {
		s.mu.Unlock()
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		s.mu.Unlock()
		return err
	}
	// The next version comes from the database, not memory, so two processes
	// sharing the file can never hand out the same version.
	var next int64
	if err := tx.QueryRow(`UPDATE meta SET value = CAST(value AS INTEGER) + 1 WHERE key = 'version' RETURNING CAST(value AS INTEGER)`).Scan(&next); err != nil {
		s.mu.Unlock()
		return err
	}
	if err := tx.Commit(); err != nil {
		s.mu.Unlock()
		return err
	}
	s.version = next
	listeners := append([]func(int64){}, s.onChange...)
	s.mu.Unlock()
	for _, f := range listeners {
		f(next)
	}
	return nil
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func insertProduct(tx *sql.Tx, p catalog.Product) error {
	_, err := tx.Exec(`INSERT INTO products (id, name, detail, category_id, price_cents, barcode, image, on_sale, position)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.Name, p.Detail, p.CategoryID, p.PriceCents, nullable(p.Barcode), p.Image, p.OnSale, p.Position)
	return err
}

// slug turns a name into a lowercase, dash-separated ID.
func slug(name string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(name) {
		if r < 128 && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			b.WriteRune(r)
			dash = false
		} else if b.Len() > 0 && !dash {
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

// uniqueID returns base, or base-2, base-3… for the first ID not in table.
func uniqueID(tx *sql.Tx, table, base, fallback string) (string, error) {
	if base == "" {
		base = fallback
	}
	for n := 1; ; n++ {
		id := base
		if n > 1 {
			id = fmt.Sprintf("%s-%d", base, n)
		}
		var exists int
		err := tx.QueryRow(`SELECT 1 FROM `+table+` WHERE id = ?`, id).Scan(&exists)
		if errors.Is(err, sql.ErrNoRows) {
			return id, nil
		}
		if err != nil {
			return "", err
		}
	}
}

// SaveProduct creates the product when its ID is empty and updates it
// otherwise. It returns the product as stored.
func (s *Store) SaveProduct(p catalog.Product) (catalog.Product, error) {
	p.Name = strings.TrimSpace(p.Name)
	p.Detail = strings.TrimSpace(p.Detail)
	p.Barcode = strings.TrimSpace(p.Barcode)
	s.mu.Lock()
	cats, err := s.categories()
	s.mu.Unlock()
	if err != nil {
		return p, err
	}
	if err := catalog.ValidateProduct(p, cats); err != nil {
		return p, err
	}
	err = s.write(func(tx *sql.Tx) error {
		if p.Barcode != "" {
			var other string
			err := tx.QueryRow(`SELECT id FROM products WHERE barcode = ?`, p.Barcode).Scan(&other)
			if err == nil && other != p.ID {
				return fieldError{&catalog.ValidationError{Field: "barcode", Message: "Another product already has this barcode"}, ErrDuplicateBarcode}
			}
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}
		if p.ID == "" {
			id, err := uniqueID(tx, "products", slug(p.Name), "product")
			if err != nil {
				return err
			}
			p.ID = id
			if err := tx.QueryRow(`SELECT COALESCE(MAX(position), -1) + 1 FROM products`).Scan(&p.Position); err != nil {
				return err
			}
			return insertProduct(tx, p)
		}
		res, err := tx.Exec(`UPDATE products SET name = ?, detail = ?, category_id = ?, price_cents = ?, barcode = ?, image = ?, on_sale = ?
			WHERE id = ?`, p.Name, p.Detail, p.CategoryID, p.PriceCents, nullable(p.Barcode), p.Image, p.OnSale, p.ID)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrNotFound
		}
		return tx.QueryRow(`SELECT position FROM products WHERE id = ?`, p.ID).Scan(&p.Position)
	})
	return p, err
}

func exec1(tx *sql.Tx, q string, args ...any) error {
	res, err := tx.Exec(q, args...)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteProduct removes a product. Its photo file stays, since another
// product may use the same picture.
func (s *Store) DeleteProduct(id string) error {
	return s.write(func(tx *sql.Tx) error { return exec1(tx, `DELETE FROM products WHERE id = ?`, id) })
}

// SetOnSale shows or hides a product on the kiosks without deleting it.
func (s *Store) SetOnSale(id string, on bool) error {
	return s.write(func(tx *sql.Tx) error { return exec1(tx, `UPDATE products SET on_sale = ? WHERE id = ?`, on, id) })
}

// SaveCategory creates a category (empty ID) at c.Position, or renames an
// existing one. A rename never moves it: order changes go through
// ReorderCategories, so a rename built from stale data can't undo a reorder.
func (s *Store) SaveCategory(c catalog.Category) (catalog.Category, error) {
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" {
		return c, &catalog.ValidationError{Field: "name", Message: "Enter a name"}
	}
	if len(c.Name) > 40 {
		return c, &catalog.ValidationError{Field: "name", Message: "Keep the name under 40 characters"}
	}
	err := s.write(func(tx *sql.Tx) error {
		if c.ID == "" {
			id, err := uniqueID(tx, "categories", slug(c.Name), "category")
			if err != nil {
				return err
			}
			c.ID = id
			_, err = tx.Exec(`INSERT INTO categories (id, name, position) VALUES (?, ?, ?)`, c.ID, c.Name, c.Position)
			return err
		}
		if err := exec1(tx, `UPDATE categories SET name = ? WHERE id = ?`, c.Name, c.ID); err != nil {
			return err
		}
		return tx.QueryRow(`SELECT position FROM categories WHERE id = ?`, c.ID).Scan(&c.Position)
	})
	return c, err
}

// ReorderCategories sets the order of all categories at once, as one change.
// ids must name every category exactly once.
func (s *Store) ReorderCategories(ids []string) error {
	return s.write(func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM categories`).Scan(&n); err != nil {
			return err
		}
		seen := map[string]bool{}
		for _, id := range ids {
			seen[id] = true
		}
		if len(ids) != n || len(seen) != n {
			return errors.New("the category list changed; reopen Categories and try again")
		}
		for i, id := range ids {
			if err := exec1(tx, `UPDATE categories SET position = ? WHERE id = ?`, i, id); err != nil {
				return err
			}
		}
		return nil
	})
}

// DeleteCategory removes a category that no product uses.
func (s *Store) DeleteCategory(id string) error {
	return s.write(func(tx *sql.Tx) error {
		var n int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM products WHERE category_id = ?`, id).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return ErrCategoryInUse
		}
		return exec1(tx, `DELETE FROM categories WHERE id = ?`, id)
	})
}
