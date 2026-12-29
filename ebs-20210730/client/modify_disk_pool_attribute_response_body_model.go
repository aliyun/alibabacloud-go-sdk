// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDiskPoolAttributeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *ModifyDiskPoolAttributeResponseBody
	GetRequestId() *string
}

type ModifyDiskPoolAttributeResponseBody struct {
	// The request ID. This ID is returned regardless of whether the API call is successful.
	//
	// example:
	//
	// 17EE62D8-064E-5404-8B0D-72122478****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ModifyDiskPoolAttributeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifyDiskPoolAttributeResponseBody) GoString() string {
	return s.String()
}

func (s *ModifyDiskPoolAttributeResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifyDiskPoolAttributeResponseBody) SetRequestId(v string) *ModifyDiskPoolAttributeResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifyDiskPoolAttributeResponseBody) Validate() error {
	return dara.Validate(s)
}
