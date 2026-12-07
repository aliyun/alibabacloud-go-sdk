// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentFileUploadRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *CreateAgentFileUploadRequestBody) *CreateAgentFileUploadRequest
	GetBody() *CreateAgentFileUploadRequestBody
	SetServiceEndpointId(v string) *CreateAgentFileUploadRequest
	GetServiceEndpointId() *string
}

type CreateAgentFileUploadRequest struct {
	// The request parameters for initiating an agent file upload.
	//
	// This parameter is required.
	Body *CreateAgentFileUploadRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// The optional service endpoint ID. If omitted, the workspace of the current agent is selected. If provided, the file space of the specified endpoint is selected.
	//
	// example:
	//
	// se-example
	ServiceEndpointId *string `json:"serviceEndpointId,omitempty" xml:"serviceEndpointId,omitempty"`
}

func (s CreateAgentFileUploadRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentFileUploadRequest) GoString() string {
	return s.String()
}

func (s *CreateAgentFileUploadRequest) GetBody() *CreateAgentFileUploadRequestBody {
	return s.Body
}

func (s *CreateAgentFileUploadRequest) GetServiceEndpointId() *string {
	return s.ServiceEndpointId
}

func (s *CreateAgentFileUploadRequest) SetBody(v *CreateAgentFileUploadRequestBody) *CreateAgentFileUploadRequest {
	s.Body = v
	return s
}

func (s *CreateAgentFileUploadRequest) SetServiceEndpointId(v string) *CreateAgentFileUploadRequest {
	s.ServiceEndpointId = &v
	return s
}

func (s *CreateAgentFileUploadRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateAgentFileUploadRequestBody struct {
	// The path of the parent directory in the selected file space. The root directory is /, and subdirectories must end with /.
	//
	// This parameter is required.
	//
	// example:
	//
	// /data/
	Directory *string `json:"directory,omitempty" xml:"directory,omitempty"`
	// The list of files to upload. Specify one item for a single file or multiple items for batch upload.
	//
	// This parameter is required.
	Files []*CreateAgentFileUploadRequestBodyFiles `json:"files,omitempty" xml:"files,omitempty" type:"Repeated"`
}

func (s CreateAgentFileUploadRequestBody) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentFileUploadRequestBody) GoString() string {
	return s.String()
}

func (s *CreateAgentFileUploadRequestBody) GetDirectory() *string {
	return s.Directory
}

func (s *CreateAgentFileUploadRequestBody) GetFiles() []*CreateAgentFileUploadRequestBodyFiles {
	return s.Files
}

func (s *CreateAgentFileUploadRequestBody) SetDirectory(v string) *CreateAgentFileUploadRequestBody {
	s.Directory = &v
	return s
}

func (s *CreateAgentFileUploadRequestBody) SetFiles(v []*CreateAgentFileUploadRequestBodyFiles) *CreateAgentFileUploadRequestBody {
	s.Files = v
	return s
}

func (s *CreateAgentFileUploadRequestBody) Validate() error {
	if s.Files != nil {
		for _, item := range s.Files {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type CreateAgentFileUploadRequestBodyFiles struct {
	// The unique identifier assigned to the file by the caller in this upload batch. This ID is used to match the returned upload session.
	//
	// This parameter is required.
	//
	// example:
	//
	// f1
	ClientFileId *string `json:"clientFileId,omitempty" xml:"clientFileId,omitempty"`
	// The name of the file to upload.
	//
	// This parameter is required.
	//
	// example:
	//
	// notes.txt
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The size of the file in bytes. A single file can be 0 to 5,000,000,000 bytes.
	//
	// This parameter is required.
	//
	// example:
	//
	// 256
	SizeBytes *int64 `json:"sizeBytes,omitempty" xml:"sizeBytes,omitempty"`
}

func (s CreateAgentFileUploadRequestBodyFiles) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentFileUploadRequestBodyFiles) GoString() string {
	return s.String()
}

func (s *CreateAgentFileUploadRequestBodyFiles) GetClientFileId() *string {
	return s.ClientFileId
}

func (s *CreateAgentFileUploadRequestBodyFiles) GetName() *string {
	return s.Name
}

func (s *CreateAgentFileUploadRequestBodyFiles) GetSizeBytes() *int64 {
	return s.SizeBytes
}

func (s *CreateAgentFileUploadRequestBodyFiles) SetClientFileId(v string) *CreateAgentFileUploadRequestBodyFiles {
	s.ClientFileId = &v
	return s
}

func (s *CreateAgentFileUploadRequestBodyFiles) SetName(v string) *CreateAgentFileUploadRequestBodyFiles {
	s.Name = &v
	return s
}

func (s *CreateAgentFileUploadRequestBodyFiles) SetSizeBytes(v int64) *CreateAgentFileUploadRequestBodyFiles {
	s.SizeBytes = &v
	return s
}

func (s *CreateAgentFileUploadRequestBodyFiles) Validate() error {
	return dara.Validate(s)
}
