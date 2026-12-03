// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDesktopStatusResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DescribeDesktopStatusResponseBody
	GetRequestId() *string
	SetStatus(v string) *DescribeDesktopStatusResponseBody
	GetStatus() *string
}

type DescribeDesktopStatusResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 1CBAFFAB-B697-4049-A9B1-67E1FC5F****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The cloud desktop status.
	//
	// example:
	//
	// Running
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
}

func (s DescribeDesktopStatusResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeDesktopStatusResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeDesktopStatusResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeDesktopStatusResponseBody) GetStatus() *string {
	return s.Status
}

func (s *DescribeDesktopStatusResponseBody) SetRequestId(v string) *DescribeDesktopStatusResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeDesktopStatusResponseBody) SetStatus(v string) *DescribeDesktopStatusResponseBody {
	s.Status = &v
	return s
}

func (s *DescribeDesktopStatusResponseBody) Validate() error {
	return dara.Validate(s)
}
