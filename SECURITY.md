# Security Policy

Open SSC is in early development; there are no supported releases yet. Security reports are still very
welcome, especially anything that lets someone change prices or the basket from outside the kiosk, read
data they shouldn't from the dashboard, or crash a kiosk over the network.

Known by design: the catalog API on port 7420 is read-only and has **no authentication**. Run it on a
trusted network.

## Reporting a vulnerability

Please **do not open a public issue.** Use GitHub's
[private vulnerability reporting](../../security/advisories/new) instead.

Include steps to reproduce and the impact. You'll get a response as soon as possible,
and credit in the fix notes if you'd like.
