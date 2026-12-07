// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEditingProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetProjectId(v string) *GetEditingProjectRequest
	GetProjectId() *string
	SetRequestSource(v string) *GetEditingProjectRequest
	GetRequestSource() *string
}

type GetEditingProjectRequest struct {
	// The ID of the cloud editing project.
	//
	// This parameter is required.
	//
	// example:
	//
	// ****fb2101bf24b2754cb318787dc****
	ProjectId *string `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
	// The identifier of the request source. Valid values:
	//
	// - OpenAPI: Default value. No timeline conversion is performed.
	//
	// - WebSDK: If this value is specified, the project timeline is automatically converted to the frontend style, and the associated media assets in the timeline are bound to the project for preview in the frontend WebSDK.
	//
	// example:
	//
	// WebSDK
	RequestSource *string `json:"RequestSource,omitempty" xml:"RequestSource,omitempty"`
}

func (s GetEditingProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s GetEditingProjectRequest) GoString() string {
	return s.String()
}

func (s *GetEditingProjectRequest) GetProjectId() *string {
	return s.ProjectId
}

func (s *GetEditingProjectRequest) GetRequestSource() *string {
	return s.RequestSource
}

func (s *GetEditingProjectRequest) SetProjectId(v string) *GetEditingProjectRequest {
	s.ProjectId = &v
	return s
}

func (s *GetEditingProjectRequest) SetRequestSource(v string) *GetEditingProjectRequest {
	s.RequestSource = &v
	return s
}

func (s *GetEditingProjectRequest) Validate() error {
	return dara.Validate(s)
}
