// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAddressIpVersionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *UpdateAddressIpVersionResponseBody
	GetJobId() *string
	SetRequestId(v string) *UpdateAddressIpVersionResponseBody
	GetRequestId() *string
}

type UpdateAddressIpVersionResponseBody struct {
	// The ID of the asynchronous change task. This parameter is returned after an actual change is submitted and can be used to query the task status. If the target version is the same as the current version, no asynchronous task ID is returned.
	//
	// example:
	//
	// 2829a2c0-47e3-4b52-bed7-ae41c0******
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0D******
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s UpdateAddressIpVersionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateAddressIpVersionResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateAddressIpVersionResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *UpdateAddressIpVersionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateAddressIpVersionResponseBody) SetJobId(v string) *UpdateAddressIpVersionResponseBody {
	s.JobId = &v
	return s
}

func (s *UpdateAddressIpVersionResponseBody) SetRequestId(v string) *UpdateAddressIpVersionResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateAddressIpVersionResponseBody) Validate() error {
	return dara.Validate(s)
}
