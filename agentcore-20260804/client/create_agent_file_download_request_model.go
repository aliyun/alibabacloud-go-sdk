// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentFileDownloadRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *CreateAgentFileDownloadRequestBody) *CreateAgentFileDownloadRequest
	GetBody() *CreateAgentFileDownloadRequestBody
	SetServiceEndpointId(v string) *CreateAgentFileDownloadRequest
	GetServiceEndpointId() *string
}

type CreateAgentFileDownloadRequest struct {
	// The request parameters for requesting the download of agent files.
	//
	// This parameter is required.
	Body *CreateAgentFileDownloadRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// The optional service endpoint ID. If omitted, the workspace of the current agent is selected. If specified, the file space of the endpoint is selected.
	//
	// example:
	//
	// se-example
	ServiceEndpointId *string `json:"serviceEndpointId,omitempty" xml:"serviceEndpointId,omitempty"`
}

func (s CreateAgentFileDownloadRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentFileDownloadRequest) GoString() string {
	return s.String()
}

func (s *CreateAgentFileDownloadRequest) GetBody() *CreateAgentFileDownloadRequestBody {
	return s.Body
}

func (s *CreateAgentFileDownloadRequest) GetServiceEndpointId() *string {
	return s.ServiceEndpointId
}

func (s *CreateAgentFileDownloadRequest) SetBody(v *CreateAgentFileDownloadRequestBody) *CreateAgentFileDownloadRequest {
	s.Body = v
	return s
}

func (s *CreateAgentFileDownloadRequest) SetServiceEndpointId(v string) *CreateAgentFileDownloadRequest {
	s.ServiceEndpointId = &v
	return s
}

func (s *CreateAgentFileDownloadRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAgentFileDownloadRequestBody struct {
	// The items selected for this operation. At least one item is required. If a directory is selected, all its descendants are included.
	//
	// This parameter is required.
	Items []*CreateAgentFileDownloadRequestBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
}

func (s CreateAgentFileDownloadRequestBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentFileDownloadRequestBody) GoString() string {
	return s.String()
}

func (s *CreateAgentFileDownloadRequestBody) GetItems() []*CreateAgentFileDownloadRequestBodyItems {
	return s.Items
}

func (s *CreateAgentFileDownloadRequestBody) SetItems(v []*CreateAgentFileDownloadRequestBodyItems) *CreateAgentFileDownloadRequestBody {
	s.Items = v
	return s
}

func (s *CreateAgentFileDownloadRequestBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateAgentFileDownloadRequestBodyItems struct {
	// The type of the item. FILE indicates a file, and DIRECTORY indicates a directory.
	//
	// This parameter is required.
	//
	// example:
	//
	// FILE
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The path of the item in the selected file space. Directory paths must end with a forward slash (/).
	//
	// This parameter is required.
	//
	// example:
	//
	// /data/notes.txt
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
}

func (s CreateAgentFileDownloadRequestBodyItems) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentFileDownloadRequestBodyItems) GoString() string {
	return s.String()
}

func (s *CreateAgentFileDownloadRequestBodyItems) GetKind() *string {
	return s.Kind
}

func (s *CreateAgentFileDownloadRequestBodyItems) GetPath() *string {
	return s.Path
}

func (s *CreateAgentFileDownloadRequestBodyItems) SetKind(v string) *CreateAgentFileDownloadRequestBodyItems {
	s.Kind = &v
	return s
}

func (s *CreateAgentFileDownloadRequestBodyItems) SetPath(v string) *CreateAgentFileDownloadRequestBodyItems {
	s.Path = &v
	return s
}

func (s *CreateAgentFileDownloadRequestBodyItems) Validate() error {
	return dara.Validate(s)
}
