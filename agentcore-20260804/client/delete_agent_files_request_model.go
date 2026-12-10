// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAgentFilesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *DeleteAgentFilesRequestBody) *DeleteAgentFilesRequest
	GetBody() *DeleteAgentFilesRequestBody
	SetServiceEndpointId(v string) *DeleteAgentFilesRequest
	GetServiceEndpointId() *string
}

type DeleteAgentFilesRequest struct {
	// The request parameters for deleting an agent file or directory.
	//
	// This parameter is required.
	Body *DeleteAgentFilesRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// The optional service endpoint ID. If omitted, the workspace of the current agent is selected. If specified, the file space of the endpoint is selected.
	//
	// example:
	//
	// se-example
	ServiceEndpointId *string `json:"serviceEndpointId,omitempty" xml:"serviceEndpointId,omitempty"`
}

func (s DeleteAgentFilesRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteAgentFilesRequest) GoString() string {
	return s.String()
}

func (s *DeleteAgentFilesRequest) GetBody() *DeleteAgentFilesRequestBody {
	return s.Body
}

func (s *DeleteAgentFilesRequest) GetServiceEndpointId() *string {
	return s.ServiceEndpointId
}

func (s *DeleteAgentFilesRequest) SetBody(v *DeleteAgentFilesRequestBody) *DeleteAgentFilesRequest {
	s.Body = v
	return s
}

func (s *DeleteAgentFilesRequest) SetServiceEndpointId(v string) *DeleteAgentFilesRequest {
	s.ServiceEndpointId = &v
	return s
}

func (s *DeleteAgentFilesRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DeleteAgentFilesRequestBody struct {
	// The selected items for this operation. At least one item is required. If a directory is selected, all its descendants are included.
	//
	// This parameter is required.
	Items []*DeleteAgentFilesRequestBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
}

func (s DeleteAgentFilesRequestBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteAgentFilesRequestBody) GoString() string {
	return s.String()
}

func (s *DeleteAgentFilesRequestBody) GetItems() []*DeleteAgentFilesRequestBodyItems {
	return s.Items
}

func (s *DeleteAgentFilesRequestBody) SetItems(v []*DeleteAgentFilesRequestBodyItems) *DeleteAgentFilesRequestBody {
	s.Items = v
	return s
}

func (s *DeleteAgentFilesRequestBody) Validate() error {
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

type DeleteAgentFilesRequestBodyItems struct {
	// The type of the item. Valid values: FILE: indicates a file. DIRECTORY: indicates a directory.
	//
	// This parameter is required.
	//
	// example:
	//
	// FILE
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The path of the item in the selected file space. A directory path must end with a forward slash (/).
	//
	// This parameter is required.
	//
	// example:
	//
	// /data/notes.txt
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
}

func (s DeleteAgentFilesRequestBodyItems) String() string {
	return dara.Prettify(s)
}

func (s DeleteAgentFilesRequestBodyItems) GoString() string {
	return s.String()
}

func (s *DeleteAgentFilesRequestBodyItems) GetKind() *string {
	return s.Kind
}

func (s *DeleteAgentFilesRequestBodyItems) GetPath() *string {
	return s.Path
}

func (s *DeleteAgentFilesRequestBodyItems) SetKind(v string) *DeleteAgentFilesRequestBodyItems {
	s.Kind = &v
	return s
}

func (s *DeleteAgentFilesRequestBodyItems) SetPath(v string) *DeleteAgentFilesRequestBodyItems {
	s.Path = &v
	return s
}

func (s *DeleteAgentFilesRequestBodyItems) Validate() error {
	return dara.Validate(s)
}
