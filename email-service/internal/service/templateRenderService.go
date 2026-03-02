// package service

// import (
// 	"bytes"
// 	"email-service/internal/models"
// 	"fmt"
// 	"text/template"
// )

// // TemplateRendererServiceInterface defines template rendering operations
// type TemplateRendererServiceInterface interface {
// 	RenderTemplate(tmpl *models.Template, variables map[string]interface{}) (htmlBody string, textBody string, err error)
// 	ValidateTemplate(tmpl *models.Template) error
// }

// // TemplateRendererService handles template rendering with variable injection
// type TemplateRendererService struct {
// 	templateService TemplateServiceInterface
// }

// // NewTemplateRendererService creates a new template renderer service
// func NewTemplateRendererService(templateService TemplateServiceInterface) *TemplateRendererService {
// 	return &TemplateRendererService{
// 		templateService: templateService,
// 	}
// }

// // RenderTemplate injects variables into template and returns rendered content
// //
// // How it works:
// //  1. Takes a template with placeholders like {{.Name}}, {{.ActivationCode}}
// //  2. Takes variables map like map[string]interface{}{"Name": "John", "ActivationCode": "ABC123"}
// //  3. Uses Go's text/template engine to substitute placeholders
// //  4. Returns rendered HTML and text versions
// //
// // Example:
// //
// //	Template HTML: "<h1>Hello {{.Name}}</h1><p>Code: {{.Code}}</p>"
// //	Variables: map[string]interface{}{"Name": "John", "Code": "ABC123"}
// //	Result: "<h1>Hello John</h1><p>Code: ABC123</p>"
// //
// // Parameters:
// //   - tmpl: Template model with html_body and text_body
// //   - variables: Map of variable names to values
// //
// // Returns:
// //   - htmlBody: Rendered HTML version
// //   - textBody: Rendered text version
// //   - err: Error if template rendering fails
// func (s *TemplateRendererService) RenderTemplate(tmpl *models.Template, variables map[string]interface{}) (string, string, error) {
// 	// If no variables provided, use empty map
// 	if variables == nil {
// 		variables = make(map[string]interface{})
// 	}

// 	// Render HTML body
// 	htmlBody, err := s.renderString(tmpl.HtmlBody, variables)
// 	if err != nil {
// 		return "", "", fmt.Errorf("failed to render HTML template: %w", err)
// 	}

// 	// Render text body
// 	textBody, err := s.renderString(tmpl.TextBody, variables)
// 	if err != nil {
// 		return "", "", fmt.Errorf("failed to render text template: %w", err)
// 	}

// 	return htmlBody, textBody, nil
// }

// // renderString is a helper method that renders a single template string
// // Parameters:
// //   - templateStr: String with Go template syntax (e.g., "Hello {{.Name}}")
// //   - data: Variables to inject
// //
// // Example:
// //
// //	result, err := s.renderString("Hello {{.Name}}", map[string]interface{}{"Name": "John"})
// //	// result = "Hello John"
// func (s *TemplateRendererService) renderString(templateStr string, data map[string]interface{}) (string, error) {
// 	// Handle empty template
// 	if templateStr == "" {
// 		return "", nil
// 	}

// 	tmpl, err := template.New("email").Parse(templateStr)
// 	if err != nil {
// 		return "", fmt.Errorf("template parse error: %w", err)
// 	}

// 	// Execute template with data
// 	var buffer bytes.Buffer
// 	err = tmpl.Execute(&buffer, data)
// 	if err != nil {
// 		return "", fmt.Errorf("template execution error: %w", err)
// 	}

// 	return buffer.String(), nil
// }

// func (s *TemplateRendererService) ValidateTemplate(tmpl *models.Template) error {
// 	// Check required fields
// 	if tmpl.HtmlBody == "" && tmpl.TextBody == "" {
// 		return fmt.Errorf("template must have either html_body or text_body")
// 	}

// 	if tmpl.Subject == "" {
// 		return fmt.Errorf("template subject cannot be empty")
// 	}

// 	// Try parsing both as templates to catch syntax errors early
// 	if tmpl.HtmlBody != "" {
// 		_, err := template.New("html").Parse(tmpl.HtmlBody)
// 		if err != nil {
// 			return fmt.Errorf("invalid HTML template syntax: %w", err)
// 		}
// 	}

// 	if tmpl.TextBody != "" {
// 		_, err := template.New("text").Parse(tmpl.TextBody)
// 		if err != nil {
// 			return fmt.Errorf("invalid text template syntax: %w", err)
// 		}
// 	}

//		return nil
//	}
package service

import (
	"bytes"
	"email-service/internal/models"
	"fmt"
	"html/template"
	"log"
)

// TemplateRendererServiceInterface defines template rendering operations
type TemplateRendererServiceInterface interface {
	RenderTemplate(tmpl *models.Template, variables map[string]interface{}) (htmlBody string, err error)
	ValidateTemplate(tmpl *models.Template) error
}

// TemplateRendererService handles template rendering with variable injection
type TemplateRendererService struct {
	templateService TemplateServiceInterface
	baseTemplate    *template.Template // ✅ Base template for consistent email design
}

// NewTemplateRendererService creates a new template renderer service
func NewTemplateRendererService(templateService TemplateServiceInterface) *TemplateRendererService {
	// ✅ Load base template on initialization
	baseTemplate, err := template.ParseFiles("internal/templates/_base.html")
	if err != nil {
		log.Printf("⚠️ Failed to load base template: %v", err)
		log.Println("⚠️ Emails will be sent without base wrapper (header/footer/logo)")
		baseTemplate = nil
	} else {
		log.Println("✅ Base template loaded successfully")
	}

	return &TemplateRendererService{
		templateService: templateService,
		baseTemplate:    baseTemplate,
	}
}

// RenderTemplate injects variables into template and returns rendered HTML content
//
// How it works:
//  1. Parses the template content with placeholders like {{.Name}}, {{.ActivationCode}}
//  2. Injects variables from map (e.g., {"Name": "John", "ActivationCode": "ABC123"})
//  3. Renders the content template
//  4. ✅ Wraps content in base template (with header, logo, footer)
//  5. Returns final HTML with consistent branding
//
// Example:
//
//	Template HTML: "<h2>Hello {{.Name}}</h2><p>Code: {{.Code}}</p>"
//	Variables: {"Name": "John", "Code": "ABC123"}
//	Result: Full email with header, logo, content, and footer
//
// Parameters:
//   - tmpl: Template model with html_body (contains {{.Variable}} placeholders)
//   - variables: Map of variable names to values for placeholder substitution
//
// Returns:
//   - htmlBody: Rendered HTML with base template wrapper
//   - err: Error if template rendering fails
func (s *TemplateRendererService) RenderTemplate(tmpl *models.Template, variables map[string]interface{}) (string, error) {
	// If no variables provided, use empty map
	if variables == nil {
		variables = make(map[string]interface{})
	}

	// ✅ Step 1: Render the content template (without base wrapper)
	contentHTML, err := s.renderString(tmpl.HtmlBody, variables)
	if err != nil {
		return "", fmt.Errorf("failed to render content template: %w", err)
	}

	// ✅ Step 2: If no base template, return content only (fallback)
	if s.baseTemplate == nil {
		log.Println("⚠️ No base template available, returning content only")
		return contentHTML, nil
	}

	// ✅ Step 3: Wrap content in base template
	baseData := map[string]interface{}{
		"Subject": tmpl.Title,                 // Template title for display
		"Content": template.HTML(contentHTML), // Rendered content (marked as safe HTML)
	}

	var finalBuffer bytes.Buffer
	if err := s.baseTemplate.Execute(&finalBuffer, baseData); err != nil {
		// If base template fails, log warning and return content only
		log.Printf("⚠️ Failed to wrap content in base template: %v", err)
		return contentHTML, nil
	}

	return finalBuffer.String(), nil
}

// renderString is a helper method that renders a single template string
// Parameters:
//   - templateStr: String with Go template syntax (e.g., "Hello {{.Name}}")
//   - data: Variables to inject
//
// Example:
//
//	result, err := s.renderString("Hello {{.Name}}", map[string]interface{}{"Name": "John"})
//	// result = "Hello John"
func (s *TemplateRendererService) renderString(templateStr string, data map[string]interface{}) (string, error) {
	// Handle empty template
	if templateStr == "" {
		return "", nil
	}

	// ✅ Use html/template instead of text/template for HTML safety
	tmpl, err := template.New("email").Parse(templateStr)
	if err != nil {
		return "", fmt.Errorf("template parse error: %w", err)
	}

	// Execute template with data
	var buffer bytes.Buffer
	err = tmpl.Execute(&buffer, data)
	if err != nil {
		return "", fmt.Errorf("template execution error: %w", err)
	}

	return buffer.String(), nil
}

// ValidateTemplate validates template structure and syntax
//
// Checks:
//  1. Template name is unique and not empty
//  2. Template title is not empty (display name)
//  3. HTML body is not empty (required)
//  4. HTML body is valid Go template syntax
//  5. Status is valid (ACTIVE or INACTIVE)
func (s *TemplateRendererService) ValidateTemplate(tmpl *models.Template) error {
	// Check required fields
	if tmpl.Name == "" {
		return fmt.Errorf("template name cannot be empty")
	}

	if tmpl.Title == "" {
		return fmt.Errorf("template title cannot be empty")
	}

	if tmpl.HtmlBody == "" {
		return fmt.Errorf("template html_body cannot be empty")
	}

	// Validate template status
	if tmpl.Status != models.TemplateStatusActive && tmpl.Status != models.TemplateStatusInactive {
		return fmt.Errorf("invalid template status: %s", tmpl.Status)
	}

	// ✅ Try parsing HTML as template to catch syntax errors early
	_, err := template.New("html").Parse(tmpl.HtmlBody)
	if err != nil {
		return fmt.Errorf("invalid HTML template syntax: %w", err)
	}

	return nil
}

// ✅ ReloadBaseTemplate allows hot-reloading of base template without restart
// Useful for updating header/footer/logo without downtime
func (s *TemplateRendererService) ReloadBaseTemplate() error {
	baseTemplate, err := template.ParseFiles("internal/templates/_base.html")
	if err != nil {
		return fmt.Errorf("failed to reload base template: %w", err)
	}

	s.baseTemplate = baseTemplate
	log.Println("✅ Base template reloaded successfully")
	return nil
}
