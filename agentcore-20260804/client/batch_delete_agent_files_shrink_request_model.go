// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchDeleteAgentFilesShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *BatchDeleteAgentFilesShrinkRequest
	GetBodyShrink() *string
	SetServiceEndpointId(v string) *BatchDeleteAgentFilesShrinkRequest
	GetServiceEndpointId() *string
}

type BatchDeleteAgentFilesShrinkRequest struct {
	// The request parameters for deleting agent files or directories.
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
	// The optional service endpoint ID. If omitted, the workspace of the current agent is selected. If specified, the file space of the endpoint is selected.
	//
	// example:
	//
	// se-example
	ServiceEndpointId *string `json:"serviceEndpointId,omitempty" xml:"serviceEndpointId,omitempty"`
}

func (s BatchDeleteAgentFilesShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchDeleteAgentFilesShrinkRequest) GoString() string {
	return s.String()
}

func (s *BatchDeleteAgentFilesShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *BatchDeleteAgentFilesShrinkRequest) GetServiceEndpointId() *string {
	return s.ServiceEndpointId
}

func (s *BatchDeleteAgentFilesShrinkRequest) SetBodyShrink(v string) *BatchDeleteAgentFilesShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *BatchDeleteAgentFilesShrinkRequest) SetServiceEndpointId(v string) *BatchDeleteAgentFilesShrinkRequest {
	s.ServiceEndpointId = &v
	return s
}

func (s *BatchDeleteAgentFilesShrinkRequest) Validate() error {
	return dara.Validate(s)
}
