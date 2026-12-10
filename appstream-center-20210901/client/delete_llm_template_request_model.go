// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteLlmTemplateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLlmTemplateId(v string) *DeleteLlmTemplateRequest
	GetLlmTemplateId() *string
	SetModelTemplateId(v string) *DeleteLlmTemplateRequest
	GetModelTemplateId() *string
}

type DeleteLlmTemplateRequest struct {
	// The ID of the model to be deleted. You can call the [ListLlmTemplates](~~ListLlmTemplates~~) operation to obtain the ID. Use the `LlmTemplateId` of the specific model, and do not use the model group ID or provider template ID.
	//
	// The model must exist and be manageable by the current account. If the model has been deleted or does not exist, `LlmTemplate.NotFound` is returned. For the procedure to handle default models, see the operation description.
	//
	// This parameter is required.
	//
	// example:
	//
	// llmt-xxxx
	LlmTemplateId *string `json:"LlmTemplateId,omitempty" xml:"LlmTemplateId,omitempty"`
	// The ID of the target business group. This parameter is required when you remove an intelligent gear, and optional when you remove a Wuying directory model or intelligent routing. If specified, only model templates in the current group are matched.
	//
	// example:
	//
	// mt-xxxxxxxx
	ModelTemplateId *string `json:"ModelTemplateId,omitempty" xml:"ModelTemplateId,omitempty"`
}

func (s DeleteLlmTemplateRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteLlmTemplateRequest) GoString() string {
	return s.String()
}

func (s *DeleteLlmTemplateRequest) GetLlmTemplateId() *string {
	return s.LlmTemplateId
}

func (s *DeleteLlmTemplateRequest) GetModelTemplateId() *string {
	return s.ModelTemplateId
}

func (s *DeleteLlmTemplateRequest) SetLlmTemplateId(v string) *DeleteLlmTemplateRequest {
	s.LlmTemplateId = &v
	return s
}

func (s *DeleteLlmTemplateRequest) SetModelTemplateId(v string) *DeleteLlmTemplateRequest {
	s.ModelTemplateId = &v
	return s
}

func (s *DeleteLlmTemplateRequest) Validate() error {
	return dara.Validate(s)
}
