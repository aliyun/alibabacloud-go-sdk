// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSkillMetaRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *UpdateSkillMetaRequestBody) *UpdateSkillMetaRequest
	GetBody() *UpdateSkillMetaRequestBody
}

type UpdateSkillMetaRequest struct {
	// The request body.
	Body *UpdateSkillMetaRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
}

func (s UpdateSkillMetaRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateSkillMetaRequest) GoString() string {
	return s.String()
}

func (s *UpdateSkillMetaRequest) GetBody() *UpdateSkillMetaRequestBody {
	return s.Body
}

func (s *UpdateSkillMetaRequest) SetBody(v *UpdateSkillMetaRequestBody) *UpdateSkillMetaRequest {
	s.Body = v
	return s
}

func (s *UpdateSkillMetaRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateSkillMetaRequestBody struct {
	// The display name of the skill. The name can be up to 128 Unicode characters in length and cannot contain line breaks or control characters. Pass an empty string to clear the display name. If you do not pass this parameter, the display name is not modified. You must provide at least one updatable field.
	//
	// example:
	//
	// Code Review Assistant
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
}

func (s UpdateSkillMetaRequestBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateSkillMetaRequestBody) GoString() string {
	return s.String()
}

func (s *UpdateSkillMetaRequestBody) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateSkillMetaRequestBody) SetDisplayName(v string) *UpdateSkillMetaRequestBody {
	s.DisplayName = &v
	return s
}

func (s *UpdateSkillMetaRequestBody) Validate() error {
	return dara.Validate(s)
}
