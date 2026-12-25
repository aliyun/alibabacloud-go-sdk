// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableProjectExtensionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DisableProjectExtensionResponseBody
	GetRequestId() *string
}

type DisableProjectExtensionResponseBody struct {
	// The request ID of the operation. This operation does not return the extension list. You can call ListEnabledExtensionsForProject to verify the result.
	//
	// example:
	//
	// 4BFA702A-9F6B-4ACF-81B5-0E6EF10EE824
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DisableProjectExtensionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DisableProjectExtensionResponseBody) GoString() string {
	return s.String()
}

func (s *DisableProjectExtensionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DisableProjectExtensionResponseBody) SetRequestId(v string) *DisableProjectExtensionResponseBody {
	s.RequestId = &v
	return s
}

func (s *DisableProjectExtensionResponseBody) Validate() error {
	return dara.Validate(s)
}
