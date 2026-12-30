package http

import (
	"io/fs"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/static"
)

// adminCSP forbids inline script/style and third-party origins; the admin UI only loads its own files.
const adminCSP = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; " +
	"connect-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'"

// AdminHandler serves the embedded RBAC admin UI under /admin.
type AdminHandler struct {
	files fs.FS
}

var _ Handler = (*AdminHandler)(nil)

// NewAdminHandler expects files rooted at the admin directory (index.html at its top level).
func NewAdminHandler(files fs.FS) *AdminHandler {
	return &AdminHandler{files: files}
}

func (h *AdminHandler) Handle(r fiber.Router) {
	r.Get("/admin*", trailingSlash, adminHeaders, static.New("", static.Config{
		FS:         h.files,
		IndexNames: []string{"index.html"},
	}))
}

// trailingSlash sends /admin to /admin/ so the page's relative asset paths resolve under /admin/.
// Routing is not strict, so this must look at the raw path instead of registering a separate /admin route.
func trailingSlash(c fiber.Ctx) error {
	if c.Path() == "/admin" {
		return c.Redirect().Status(fiber.StatusMovedPermanently).To("/admin/")
	}
	return c.Next()
}

func adminHeaders(c fiber.Ctx) error {
	c.Set(fiber.HeaderContentSecurityPolicy, adminCSP)
	c.Set(fiber.HeaderXContentTypeOptions, "nosniff")
	c.Set(fiber.HeaderReferrerPolicy, "no-referrer")
	c.Set(fiber.HeaderXFrameOptions, "DENY")
	// Always revalidate so a deploy never runs a stale UI against a newer API.
	c.Set(fiber.HeaderCacheControl, "no-cache")
	return c.Next()
}
