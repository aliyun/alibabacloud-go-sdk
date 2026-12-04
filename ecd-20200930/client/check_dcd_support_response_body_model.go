// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckDcdSupportResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v bool) *CheckDcdSupportResponseBody
	GetData() *bool
	SetRequestId(v string) *CheckDcdSupportResponseBody
	GetRequestId() *string
}

type CheckDcdSupportResponseBody struct {
	// Indicates whether the specified region supports component disks.
	Data *bool `json:"Data,omitempty" xml:"Data,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// A87DBB05-653A-5E4B-B72B-5F4A1E07****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CheckDcdSupportResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CheckDcdSupportResponseBody) GoString() string {
	return s.String()
}

func (s *CheckDcdSupportResponseBody) GetData() *bool {
	return s.Data
}

func (s *CheckDcdSupportResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CheckDcdSupportResponseBody) SetData(v bool) *CheckDcdSupportResponseBody {
	s.Data = &v
	return s
}

func (s *CheckDcdSupportResponseBody) SetRequestId(v string) *CheckDcdSupportResponseBody {
	s.RequestId = &v
	return s
}

func (s *CheckDcdSupportResponseBody) Validate() error {
	return dara.Validate(s)
}
