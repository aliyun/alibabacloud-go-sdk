// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCommitAgentFileUploadShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *CommitAgentFileUploadShrinkRequest
	GetBodyShrink() *string
	SetServiceEndpointId(v string) *CommitAgentFileUploadShrinkRequest
	GetServiceEndpointId() *string
}

type CommitAgentFileUploadShrinkRequest struct {
	// The request parameters for submitting an agent file upload.
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
	// The optional service endpoint ID. If omitted, the workspace of the current agent is selected. If specified, the file space of the endpoint is selected. The space used during submission is the same as the one used when the upload session was created.
	//
	// example:
	//
	// se-example
	ServiceEndpointId *string `json:"serviceEndpointId,omitempty" xml:"serviceEndpointId,omitempty"`
}

func (s CommitAgentFileUploadShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s CommitAgentFileUploadShrinkRequest) GoString() string {
	return s.String()
}

func (s *CommitAgentFileUploadShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *CommitAgentFileUploadShrinkRequest) GetServiceEndpointId() *string {
	return s.ServiceEndpointId
}

func (s *CommitAgentFileUploadShrinkRequest) SetBodyShrink(v string) *CommitAgentFileUploadShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *CommitAgentFileUploadShrinkRequest) SetServiceEndpointId(v string) *CommitAgentFileUploadShrinkRequest {
	s.ServiceEndpointId = &v
	return s
}

func (s *CommitAgentFileUploadShrinkRequest) Validate() error {
	return dara.Validate(s)
}
