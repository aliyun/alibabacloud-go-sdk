// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyInstanceMetadataResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifyInstanceMetadataResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ModifyInstanceMetadataResponseBody
	GetSuccess() *bool
}

type ModifyInstanceMetadataResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-E5F6-4718-9012-1234567890AB
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful.
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ModifyInstanceMetadataResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyInstanceMetadataResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyInstanceMetadataResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyInstanceMetadataResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ModifyInstanceMetadataResponseBody) SetRequestId(v string) *ModifyInstanceMetadataResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyInstanceMetadataResponseBody) SetSuccess(v bool) *ModifyInstanceMetadataResponseBody {
	s.Success = &v
	return s
}

func (s *ModifyInstanceMetadataResponseBody) Validate() error {
	return dara.Validate(s)
}
