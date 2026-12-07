// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentDirectoryRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *CreateAgentDirectoryRequestBody) *CreateAgentDirectoryRequest
	GetBody() *CreateAgentDirectoryRequestBody
	SetServiceEndpointId(v string) *CreateAgentDirectoryRequest
	GetServiceEndpointId() *string
}

type CreateAgentDirectoryRequest struct {
	// The request parameters for creating an agent file directory.
	//
	// This parameter is required.
	Body *CreateAgentDirectoryRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// The optional service endpoint ID. If omitted, the workspace of the current agent is selected. If specified, the file space of the endpoint is selected.
	//
	// example:
	//
	// se-example
	ServiceEndpointId *string `json:"serviceEndpointId,omitempty" xml:"serviceEndpointId,omitempty"`
}

func (s CreateAgentDirectoryRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentDirectoryRequest) GoString() string {
	return s.String()
}

func (s *CreateAgentDirectoryRequest) GetBody() *CreateAgentDirectoryRequestBody {
	return s.Body
}

func (s *CreateAgentDirectoryRequest) GetServiceEndpointId() *string {
	return s.ServiceEndpointId
}

func (s *CreateAgentDirectoryRequest) SetBody(v *CreateAgentDirectoryRequestBody) *CreateAgentDirectoryRequest {
	s.Body = v
	return s
}

func (s *CreateAgentDirectoryRequest) SetServiceEndpointId(v string) *CreateAgentDirectoryRequest {
	s.ServiceEndpointId = &v
	return s
}

func (s *CreateAgentDirectoryRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAgentDirectoryRequestBody struct {
	// The path of the parent directory in the selected file space. The root directory is /, and subdirectories end with /.
	//
	// This parameter is required.
	//
	// example:
	//
	// /data/
	Directory *string `json:"directory,omitempty" xml:"directory,omitempty"`
	// The name of the new subdirectory, excluding the parent directory path.
	//
	// This parameter is required.
	//
	// example:
	//
	// archive
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s CreateAgentDirectoryRequestBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentDirectoryRequestBody) GoString() string {
	return s.String()
}

func (s *CreateAgentDirectoryRequestBody) GetDirectory() *string {
	return s.Directory
}

func (s *CreateAgentDirectoryRequestBody) GetName() *string {
	return s.Name
}

func (s *CreateAgentDirectoryRequestBody) SetDirectory(v string) *CreateAgentDirectoryRequestBody {
	s.Directory = &v
	return s
}

func (s *CreateAgentDirectoryRequestBody) SetName(v string) *CreateAgentDirectoryRequestBody {
	s.Name = &v
	return s
}

func (s *CreateAgentDirectoryRequestBody) Validate() error {
	return dara.Validate(s)
}
