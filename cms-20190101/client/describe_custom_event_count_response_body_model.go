// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeCustomEventCountResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeCustomEventCountResponseBody
	GetCode() *string
	SetCustomEventCounts(v *DescribeCustomEventCountResponseBodyCustomEventCounts) *DescribeCustomEventCountResponseBody
	GetCustomEventCounts() *DescribeCustomEventCountResponseBodyCustomEventCounts
	SetMessage(v string) *DescribeCustomEventCountResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeCustomEventCountResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeCustomEventCountResponseBody
	GetSuccess() *bool
}

type DescribeCustomEventCountResponseBody struct {
	// The HTTP status code.
	//
	// >A status code of 200 indicates success.
	//
	// example:
	//
	// 200
	Code              *string                                                `json:"Code,omitempty" xml:"Code,omitempty"`
	CustomEventCounts *DescribeCustomEventCountResponseBodyCustomEventCounts `json:"CustomEventCounts,omitempty" xml:"CustomEventCounts,omitempty" type:"Struct"`
	// The returned message. A success message is returned if the request is successful. The cause of the failure is returned if the request fails.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 60912C8D-B340-4253-ADE7-61ACDFD25CFC
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the operation was successful. A value of true indicates success. A value of false indicates failure.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeCustomEventCountResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeCustomEventCountResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeCustomEventCountResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeCustomEventCountResponseBody) GetCustomEventCounts() *DescribeCustomEventCountResponseBodyCustomEventCounts {
	return s.CustomEventCounts
}

func (s *DescribeCustomEventCountResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeCustomEventCountResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeCustomEventCountResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeCustomEventCountResponseBody) SetCode(v string) *DescribeCustomEventCountResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeCustomEventCountResponseBody) SetCustomEventCounts(v *DescribeCustomEventCountResponseBodyCustomEventCounts) *DescribeCustomEventCountResponseBody {
	s.CustomEventCounts = v
	return s
}

func (s *DescribeCustomEventCountResponseBody) SetMessage(v string) *DescribeCustomEventCountResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeCustomEventCountResponseBody) SetRequestId(v string) *DescribeCustomEventCountResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeCustomEventCountResponseBody) SetSuccess(v bool) *DescribeCustomEventCountResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeCustomEventCountResponseBody) Validate() error {
	if s.CustomEventCounts != nil {
		if err := s.CustomEventCounts.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeCustomEventCountResponseBodyCustomEventCounts struct {
	CustomEventCount []*DescribeCustomEventCountResponseBodyCustomEventCountsCustomEventCount `json:"CustomEventCount,omitempty" xml:"CustomEventCount,omitempty" type:"Repeated"`
}

func (s DescribeCustomEventCountResponseBodyCustomEventCounts) String() string {
	return dara.Prettify(s)
}

func (s DescribeCustomEventCountResponseBodyCustomEventCounts) GoString() string {
	return s.String()
}

func (s *DescribeCustomEventCountResponseBodyCustomEventCounts) GetCustomEventCount() []*DescribeCustomEventCountResponseBodyCustomEventCountsCustomEventCount {
	return s.CustomEventCount
}

func (s *DescribeCustomEventCountResponseBodyCustomEventCounts) SetCustomEventCount(v []*DescribeCustomEventCountResponseBodyCustomEventCountsCustomEventCount) *DescribeCustomEventCountResponseBodyCustomEventCounts {
	s.CustomEventCount = v
	return s
}

func (s *DescribeCustomEventCountResponseBodyCustomEventCounts) Validate() error {
	if s.CustomEventCount != nil {
		for _, item := range s.CustomEventCount {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeCustomEventCountResponseBodyCustomEventCountsCustomEventCount struct {
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	Num  *int32  `json:"Num,omitempty" xml:"Num,omitempty"`
	Time *int64  `json:"Time,omitempty" xml:"Time,omitempty"`
}

func (s DescribeCustomEventCountResponseBodyCustomEventCountsCustomEventCount) String() string {
	return dara.Prettify(s)
}

func (s DescribeCustomEventCountResponseBodyCustomEventCountsCustomEventCount) GoString() string {
	return s.String()
}

func (s *DescribeCustomEventCountResponseBodyCustomEventCountsCustomEventCount) GetName() *string {
	return s.Name
}

func (s *DescribeCustomEventCountResponseBodyCustomEventCountsCustomEventCount) GetNum() *int32 {
	return s.Num
}

func (s *DescribeCustomEventCountResponseBodyCustomEventCountsCustomEventCount) GetTime() *int64 {
	return s.Time
}

func (s *DescribeCustomEventCountResponseBodyCustomEventCountsCustomEventCount) SetName(v string) *DescribeCustomEventCountResponseBodyCustomEventCountsCustomEventCount {
	s.Name = &v
	return s
}

func (s *DescribeCustomEventCountResponseBodyCustomEventCountsCustomEventCount) SetNum(v int32) *DescribeCustomEventCountResponseBodyCustomEventCountsCustomEventCount {
	s.Num = &v
	return s
}

func (s *DescribeCustomEventCountResponseBodyCustomEventCountsCustomEventCount) SetTime(v int64) *DescribeCustomEventCountResponseBodyCustomEventCountsCustomEventCount {
	s.Time = &v
	return s
}

func (s *DescribeCustomEventCountResponseBodyCustomEventCountsCustomEventCount) Validate() error {
	return dara.Validate(s)
}
