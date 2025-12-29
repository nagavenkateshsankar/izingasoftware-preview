package handler

import (
	"net/http"

	"izingasoftware-web/internal/app/views/pages"

	"github.com/a-h/templ"
	"github.com/gin-gonic/gin"
)

// render is a helper function to render templ components
func render(c *gin.Context, status int, component templ.Component) {
	c.Status(status)
	c.Header("Content-Type", "text/html; charset=utf-8")
	if err := component.Render(c.Request.Context(), c.Writer); err != nil {
		c.String(http.StatusInternalServerError, "Error rendering page")
	}
}

// Home renders the homepage
func Home(c *gin.Context) {
	render(c, http.StatusOK, pages.Home())
}

// Products renders the products overview page
func Products(c *gin.Context) {
	render(c, http.StatusOK, pages.Products())
}

// DeviceLab renders the DeviceLab product page
func DeviceLab(c *gin.Context) {
	render(c, http.StatusOK, pages.DeviceLab())
}

// RobusTest renders the RobusTest product page
func RobusTest(c *gin.Context) {
	render(c, http.StatusOK, pages.RobusTest())
}

// About renders the about page
func About(c *gin.Context) {
	render(c, http.StatusOK, pages.About())
}

// Contact renders the contact page
func Contact(c *gin.Context) {
	render(c, http.StatusOK, pages.Contact("", "", false))
}

// ContactSubmit handles contact form submissions
func ContactSubmit(c *gin.Context) {
	name := c.PostForm("name")
	email := c.PostForm("email")
	company := c.PostForm("company")
	product := c.PostForm("product")
	message := c.PostForm("message")

	// Basic validation
	if name == "" || email == "" || message == "" {
		render(c, http.StatusBadRequest, pages.Contact("Please fill in all required fields.", "", false))
		return
	}

	// TODO: Integrate with SendGrid or other email service
	// For now, just log and show success
	_ = company
	_ = product

	render(c, http.StatusOK, pages.Contact("", "Thank you for your message! We'll get back to you within 24 hours.", true))
}

// Privacy renders the privacy policy page
func Privacy(c *gin.Context) {
	render(c, http.StatusOK, pages.Privacy())
}

// Terms renders the terms of service page
func Terms(c *gin.Context) {
	render(c, http.StatusOK, pages.Terms())
}

// NotFound renders the 404 page
func NotFound(c *gin.Context) {
	render(c, http.StatusNotFound, pages.NotFound())
}
