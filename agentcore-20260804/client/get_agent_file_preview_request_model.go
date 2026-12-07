// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentFilePreviewRequest interface {
	dara.Model
	String() string
	GoString() string
	SetPath(v string) *GetAgentFilePreviewRequest
	GetPath() *string
	SetServiceEndpointId(v string) *GetAgentFilePreviewRequest
	GetServiceEndpointId() *string
}

type GetAgentFilePreviewRequest struct {
	// The path of the entry in the selected file space. A directory path ends with a forward slash (/).
	//
	// This parameter is required.
	//
	// example:
	//
	// /data/notes.txt
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
	// The optional service endpoint ID. If omitted, the workspace of the current agent is selected. If specified, the file space of the endpoint is selected.
	//
	// example:
	//
	// se-example
	ServiceEndpointId *string `json:"serviceEndpointId,omitempty" xml:"serviceEndpointId,omitempty"`
}

func (s GetAgentFilePreviewRequest) String() string {
	return dara.Prettify(s)
}

func (s GetAgentFilePreviewRequest) GoString() string {
	return s.String()
}

func (s *GetAgentFilePreviewRequest) GetPath() *string {
	return s.Path
}

func (s *GetAgentFilePreviewRequest) GetServiceEndpointId() *string {
	return s.ServiceEndpointId
}

func (s *GetAgentFilePreviewRequest) SetPath(v string) *GetAgentFilePreviewRequest {
	s.Path = &v
	return s
}

func (s *GetAgentFilePreviewRequest) SetServiceEndpointId(v string) *GetAgentFilePreviewRequest {
	s.ServiceEndpointId = &v
	return s
}

func (s *GetAgentFilePreviewRequest) Validate() error {
	return dara.Validate(s)
}
