// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePvtzGlobalAlertResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *UpdatePvtzGlobalAlertResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *UpdatePvtzGlobalAlertResponseBody
	GetSuccess() *bool
}

type UpdatePvtzGlobalAlertResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 7B96F4C9-3D52-450B-8A6A-19C720DE4831
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the operation was successful. Valid values:
	//
	// - true: The operation was successful.
	//
	// - false: The operation failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s UpdatePvtzGlobalAlertResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdatePvtzGlobalAlertResponseBody) GoString() string {
	return s.String()
}

func (s *UpdatePvtzGlobalAlertResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdatePvtzGlobalAlertResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *UpdatePvtzGlobalAlertResponseBody) SetRequestId(v string) *UpdatePvtzGlobalAlertResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdatePvtzGlobalAlertResponseBody) SetSuccess(v bool) *UpdatePvtzGlobalAlertResponseBody {
	s.Success = &v
	return s
}

func (s *UpdatePvtzGlobalAlertResponseBody) Validate() error {
	return dara.Validate(s)
}
