// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCommitAgentFileUploadRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *CommitAgentFileUploadRequestBody) *CommitAgentFileUploadRequest
	GetBody() *CommitAgentFileUploadRequestBody
	SetServiceEndpointId(v string) *CommitAgentFileUploadRequest
	GetServiceEndpointId() *string
}

type CommitAgentFileUploadRequest struct {
	// The request parameters for submitting an agent file upload.
	//
	// This parameter is required.
	Body *CommitAgentFileUploadRequestBody `json:"body,omitempty" xml:"body,omitempty" type:"Struct"`
	// The optional service endpoint ID. If omitted, the workspace of the current agent is selected. If specified, the file space of the endpoint is selected. The space used during submission is the same as the one used when the upload session was created.
	//
	// example:
	//
	// se-example
	ServiceEndpointId *string `json:"serviceEndpointId,omitempty" xml:"serviceEndpointId,omitempty"`
}

func (s CommitAgentFileUploadRequest) String() string {
	return dara.Prettify(s)
}

func (s CommitAgentFileUploadRequest) GoString() string {
	return s.String()
}

func (s *CommitAgentFileUploadRequest) GetBody() *CommitAgentFileUploadRequestBody {
	return s.Body
}

func (s *CommitAgentFileUploadRequest) GetServiceEndpointId() *string {
	return s.ServiceEndpointId
}

func (s *CommitAgentFileUploadRequest) SetBody(v *CommitAgentFileUploadRequestBody) *CommitAgentFileUploadRequest {
	s.Body = v
	return s
}

func (s *CommitAgentFileUploadRequest) SetServiceEndpointId(v string) *CommitAgentFileUploadRequest {
	s.ServiceEndpointId = &v
	return s
}

func (s *CommitAgentFileUploadRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CommitAgentFileUploadRequestBody struct {
	// The staging credential of the current upload session. Pass it back as is when submitting the publish request after a direct file upload.
	//
	// This parameter is required.
	//
	// example:
	//
	// ref-u1
	Receipt *string `json:"receipt,omitempty" xml:"receipt,omitempty"`
}

func (s CommitAgentFileUploadRequestBody) String() string {
	return dara.Prettify(s)
}

func (s CommitAgentFileUploadRequestBody) GoString() string {
	return s.String()
}

func (s *CommitAgentFileUploadRequestBody) GetReceipt() *string {
	return s.Receipt
}

func (s *CommitAgentFileUploadRequestBody) SetReceipt(v string) *CommitAgentFileUploadRequestBody {
	s.Receipt = &v
	return s
}

func (s *CommitAgentFileUploadRequestBody) Validate() error {
	return dara.Validate(s)
}
