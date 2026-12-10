//go:build linux && cgo

package scanner

/*
#include <errno.h>
#include <stdlib.h>
#include <fcntl.h>
#include <string.h>
#include <sys/ioctl.h>
#include <sys/mman.h>
#include <poll.h>
#include <unistd.h>
#include <linux/videodev2.h>

#define CAM_BUFS 4

typedef struct {
	int fd;
	int n;
	void *buf[CAM_BUFS];
	size_t len[CAM_BUFS];
	int width, height, stride;
	int saved_priority; // exposure_dynamic_framerate before we changed it, or -1
} cam;

static int xioctl(int fd, unsigned long req, void *arg) {
	int r;
	do { r = ioctl(fd, req, arg); } while (r == -1 && errno == EINTR);
	return r;
}

static void cam_close(cam *c) {
	if (c->fd < 0) return;
	enum v4l2_buf_type type = V4L2_BUF_TYPE_VIDEO_CAPTURE;
	xioctl(c->fd, VIDIOC_STREAMOFF, &type);
	if (c->saved_priority >= 0) {
		struct v4l2_control ctl = {V4L2_CID_EXPOSURE_AUTO_PRIORITY, c->saved_priority};
		xioctl(c->fd, VIDIOC_S_CTRL, &ctl);
	}
	for (int i = 0; i < c->n; i++) munmap(c->buf[i], c->len[i]);
	close(c->fd);
	c->fd = -1;
	c->n = 0;
}

// cam_open starts streaming YUYV frames at about w x h. It returns 0, or an
// errno (EPROTO when the camera can't give YUYV, ENOBUFS when it can't
// give at least 2 frame buffers).
static int cam_open(const char *path, int w, int h, cam *c) {
	memset(c, 0, sizeof *c);
	c->saved_priority = -1;
	c->fd = open(path, O_RDWR | O_NONBLOCK);
	if (c->fd < 0) return errno;

	struct v4l2_format f = {0};
	f.type = V4L2_BUF_TYPE_VIDEO_CAPTURE;
	f.fmt.pix.width = w;
	f.fmt.pix.height = h;
	f.fmt.pix.pixelformat = V4L2_PIX_FMT_YUYV;
	f.fmt.pix.field = V4L2_FIELD_NONE;
	if (xioctl(c->fd, VIDIOC_S_FMT, &f) < 0) { int e = errno; cam_close(c); return e; }
	if (f.fmt.pix.pixelformat != V4L2_PIX_FMT_YUYV) { cam_close(c); return EPROTO; }
	c->width = f.fmt.pix.width;
	c->height = f.fmt.pix.height;
	c->stride = f.fmt.pix.bytesperline ? f.fmt.pix.bytesperline : c->width * 2;

	// Ask for 30 frames a second, and keep it in dim light: with "dynamic
	// framerate" on, the camera drops to 15 fps and exposes twice as long,
	// which blurs bars on anything not held perfectly still. Both are best
	// effort; the previous setting comes back in cam_close.
	struct v4l2_streamparm parm = {0};
	parm.type = V4L2_BUF_TYPE_VIDEO_CAPTURE;
	parm.parm.capture.timeperframe.numerator = 1;
	parm.parm.capture.timeperframe.denominator = 30;
	xioctl(c->fd, VIDIOC_S_PARM, &parm);
	struct v4l2_control prio = {V4L2_CID_EXPOSURE_AUTO_PRIORITY, 0};
	if (xioctl(c->fd, VIDIOC_G_CTRL, &prio) == 0) {
		int was = prio.value;
		prio.value = 0;
		if (was != 0 && xioctl(c->fd, VIDIOC_S_CTRL, &prio) == 0) c->saved_priority = was;
	}

	struct v4l2_requestbuffers req = {0};
	req.count = CAM_BUFS;
	req.type = V4L2_BUF_TYPE_VIDEO_CAPTURE;
	req.memory = V4L2_MEMORY_MMAP;
	if (xioctl(c->fd, VIDIOC_REQBUFS, &req) < 0) { int e = errno; cam_close(c); return e; }
	if (req.count < 2) { cam_close(c); return ENOBUFS; }
	if (req.count > CAM_BUFS) req.count = CAM_BUFS;

	for (unsigned i = 0; i < req.count; i++) {
		struct v4l2_buffer b = {0};
		b.type = V4L2_BUF_TYPE_VIDEO_CAPTURE;
		b.memory = V4L2_MEMORY_MMAP;
		b.index = i;
		if (xioctl(c->fd, VIDIOC_QUERYBUF, &b) < 0) { int e = errno; cam_close(c); return e; }
		void *p = mmap(NULL, b.length, PROT_READ | PROT_WRITE, MAP_SHARED, c->fd, b.m.offset);
		if (p == MAP_FAILED) { int e = errno; cam_close(c); return e; }
		c->buf[i] = p;
		c->len[i] = b.length;
		c->n = i + 1;
		if (xioctl(c->fd, VIDIOC_QBUF, &b) < 0) { int e = errno; cam_close(c); return e; }
	}
	enum v4l2_buf_type type = V4L2_BUF_TYPE_VIDEO_CAPTURE;
	if (xioctl(c->fd, VIDIOC_STREAMON, &type) < 0) { int e = errno; cam_close(c); return e; }
	return 0;
}

// cam_read waits up to 2 s for a frame and copies its luma (width*height
// bytes) into dst. It returns 0, or an errno (ETIMEDOUT when no frame came).
static int cam_read(cam *c, unsigned char *dst) {
	// poll, not select: select can't take an fd of 1024 or more, and a
	// WebKit process opens plenty.
	struct pollfd p = {c->fd, POLLIN, 0};
	int r = poll(&p, 1, 2000);
	if (r < 0) return errno == EINTR ? EAGAIN : errno;
	if (r == 0) return ETIMEDOUT;

	struct v4l2_buffer b = {0};
	b.type = V4L2_BUF_TYPE_VIDEO_CAPTURE;
	b.memory = V4L2_MEMORY_MMAP;
	if (xioctl(c->fd, VIDIOC_DQBUF, &b) < 0) return errno;
	if (b.index < (unsigned)c->n && b.bytesused >= (unsigned)(c->stride * (c->height - 1) + c->width * 2)) {
		const unsigned char *src = c->buf[b.index];
		for (int y = 0; y < c->height; y++) {
			const unsigned char *row = src + y * c->stride;
			unsigned char *out = dst + y * c->width;
			for (int x = 0; x < c->width; x++) out[x] = row[2 * x];
		}
	} else {
		b.flags |= V4L2_BUF_FLAG_ERROR;
	}
	int bad = b.flags & V4L2_BUF_FLAG_ERROR;
	if (xioctl(c->fd, VIDIOC_QBUF, &b) < 0) return errno;
	return bad ? EAGAIN : 0;
}
*/
import "C"

import (
	"errors"
	"fmt"
	"image"
	"syscall"
	"unsafe"
)

// errNoFrame means one frame was skipped (damaged or interrupted); read again.
var errNoFrame = errors.New("camera skipped a frame")

// Camera streams grayscale frames from a V4L2 device. It is not safe for
// concurrent use.
type Camera struct {
	c   C.cam
	img *image.Gray
}

// OpenCamera starts streaming from path at about w x h (the driver picks the
// nearest size it supports).
func OpenCamera(path string, w, h int) (*Camera, error) {
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	cam := &Camera{}
	if e := C.cam_open(cpath, C.int(w), C.int(h), &cam.c); e != 0 {
		if syscall.Errno(e) == syscall.EPROTO {
			return nil, fmt.Errorf("%s: camera can't send YUYV frames", path)
		}
		if syscall.Errno(e) == syscall.ENOBUFS {
			return nil, fmt.Errorf("%s: camera gave too few frame buffers", path)
		}
		return nil, fmt.Errorf("%s: %w", path, syscall.Errno(e))
	}
	cam.img = image.NewGray(image.Rect(0, 0, int(cam.c.width), int(cam.c.height)))
	return cam, nil
}

// Next waits for the next frame. The returned image is reused by the next
// call.
func (c *Camera) Next() (*image.Gray, error) {
	switch e := syscall.Errno(C.cam_read(&c.c, (*C.uchar)(unsafe.Pointer(&c.img.Pix[0])))); e {
	case 0:
		return c.img, nil
	case syscall.EAGAIN:
		return nil, errNoFrame
	default:
		return nil, e
	}
}

// Close stops streaming and releases the device.
func (c *Camera) Close() {
	C.cam_close(&c.c)
}
