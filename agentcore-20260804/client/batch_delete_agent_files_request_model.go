// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchDeleteAgentFilesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *BatchDeleteAgentFilesRequestBody) *BatchDeleteAgentFilesRequest
	GetBody() *BatchDeleteAgentFilesRequestBody
	SetServiceEndpointId(v string) *BatchDeleteAgentFilesRequest
	GetServiceEndpointId() *string
}

type BatchDeleteAgentFilesRequest struct {
	// The request parameters for deleting agent files or directories.
	//
	// This parameter is required.
	Body *BatchDeleteAgentFilesRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// The optional service endpoint ID. If omitted, the workspace of the current agent is selected. If specified, the file space of the endpoint is selected.
	//
	// example:
	//
	// se-example
	ServiceEndpointId *string `json:"serviceEndpointId,omitempty" xml:"serviceEndpointId,omitempty"`
}

func (s BatchDeleteAgentFilesRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchDeleteAgentFilesRequest) GoString() string {
	return s.String()
}

func (s *BatchDeleteAgentFilesRequest) GetBody() *BatchDeleteAgentFilesRequestBody {
	return s.Body
}

func (s *BatchDeleteAgentFilesRequest) GetServiceEndpointId() *string {
	return s.ServiceEndpointId
}

func (s *BatchDeleteAgentFilesRequest) SetBody(v *BatchDeleteAgentFilesRequestBody) *BatchDeleteAgentFilesRequest {
	s.Body = v
	return s
}

func (s *BatchDeleteAgentFilesRequest) SetServiceEndpointId(v string) *BatchDeleteAgentFilesRequest {
	s.ServiceEndpointId = &v
	return s
}

func (s *BatchDeleteAgentFilesRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type BatchDeleteAgentFilesRequestBody struct {
	// The selected items for this operation. At least one item is required. When a directory is selected, all its descendants are included.
	//
	// This parameter is required.
	Items []*BatchDeleteAgentFilesRequestBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
}

func (s BatchDeleteAgentFilesRequestBody) String() string {
	return dara.Prettify(s)
}

func (s BatchDeleteAgentFilesRequestBody) GoString() string {
	return s.String()
}

func (s *BatchDeleteAgentFilesRequestBody) GetItems() []*BatchDeleteAgentFilesRequestBodyItems {
	return s.Items
}

func (s *BatchDeleteAgentFilesRequestBody) SetItems(v []*BatchDeleteAgentFilesRequestBodyItems) *BatchDeleteAgentFilesRequestBody {
	s.Items = v
	return s
}

func (s *BatchDeleteAgentFilesRequestBody) Validate() error {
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

type BatchDeleteAgentFilesRequestBodyItems struct {
	// The type of the item. FILE indicates a file, and DIRECTORY indicates a directory.
	//
	// This parameter is required.
	//
	// example:
	//
	// FILE
	Kind *string `json:"kind,omitempty" xml:"kind,omitempty"`
	// The path of the item in the selected file space. Directory paths end with a forward slash (/).
	//
	// This parameter is required.
	//
	// example:
	//
	// /data/notes.txt
	Path *string `json:"path,omitempty" xml:"path,omitempty"`
}

func (s BatchDeleteAgentFilesRequestBodyItems) String() string {
	return dara.Prettify(s)
}

func (s BatchDeleteAgentFilesRequestBodyItems) GoString() string {
	return s.String()
}

func (s *BatchDeleteAgentFilesRequestBodyItems) GetKind() *string {
	return s.Kind
}

func (s *BatchDeleteAgentFilesRequestBodyItems) GetPath() *string {
	return s.Path
}

func (s *BatchDeleteAgentFilesRequestBodyItems) SetKind(v string) *BatchDeleteAgentFilesRequestBodyItems {
	s.Kind = &v
	return s
}

func (s *BatchDeleteAgentFilesRequestBodyItems) SetPath(v string) *BatchDeleteAgentFilesRequestBodyItems {
	s.Path = &v
	return s
}

func (s *BatchDeleteAgentFilesRequestBodyItems) Validate() error {
	return dara.Validate(s)
}
