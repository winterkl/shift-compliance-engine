package di

import (
	tk_template_service "github.com/winterkl/shift-compliance-engine/internal/domain/tk_template/models"
)

func (c *Container) TKTemplateService() *tk_template_service.TKTemplateService {
	if c.tkTemplateService == nil {
		c.tkTemplateService = tk_template_service.NewTKTemplateService(c.TKTemplateRepo(), c.TKTemplateRepo())
	}

	return c.tkTemplateService
}
