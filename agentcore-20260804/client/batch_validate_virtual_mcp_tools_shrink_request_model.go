// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchValidateVirtualMcpToolsShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBodyShrink(v string) *BatchValidateVirtualMcpToolsShrinkRequest
	GetBodyShrink() *string
}

type BatchValidateVirtualMcpToolsShrinkRequest struct {
	// The batch validation request.
	//
	// This parameter is required.
	BodyShrink *string `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BatchValidateVirtualMcpToolsShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s BatchValidateVirtualMcpToolsShrinkRequest) GoString() string {
	return s.String()
}

func (s *BatchValidateVirtualMcpToolsShrinkRequest) GetBodyShrink() *string {
	return s.BodyShrink
}

func (s *BatchValidateVirtualMcpToolsShrinkRequest) SetBodyShrink(v string) *BatchValidateVirtualMcpToolsShrinkRequest {
	s.BodyShrink = &v
	return s
}

func (s *BatchValidateVirtualMcpToolsShrinkRequest) Validate() error {
	return dara.Validate(s)
}
