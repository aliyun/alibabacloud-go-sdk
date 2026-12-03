// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAvailableInstanceTypesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeAvailableInstanceTypesResponseBody
	GetCode() *string
	SetInstanceTypes(v *DescribeAvailableInstanceTypesResponseBodyInstanceTypes) *DescribeAvailableInstanceTypesResponseBody
	GetInstanceTypes() *DescribeAvailableInstanceTypesResponseBodyInstanceTypes
	SetMessage(v string) *DescribeAvailableInstanceTypesResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *DescribeAvailableInstanceTypesResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeAvailableInstanceTypesResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeAvailableInstanceTypesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeAvailableInstanceTypesResponseBody
	GetSuccess() *bool
	SetTotalCount(v int32) *DescribeAvailableInstanceTypesResponseBody
	GetTotalCount() *int32
}

type DescribeAvailableInstanceTypesResponseBody struct {
	// The return code.
	//
	// example:
	//
	// 200
	Code          *string                                                  `json:"Code,omitempty" xml:"Code,omitempty"`
	InstanceTypes *DescribeAvailableInstanceTypesResponseBodyInstanceTypes `json:"InstanceTypes,omitempty" xml:"InstanceTypes,omitempty" type:"Struct"`
	// The response message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The page size.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 1A7577E8-755A-5BF5-A6BA-B87286D0743F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of instances returned.
	//
	// example:
	//
	// 11
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeAvailableInstanceTypesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeAvailableInstanceTypesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeAvailableInstanceTypesResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeAvailableInstanceTypesResponseBody) GetInstanceTypes() *DescribeAvailableInstanceTypesResponseBodyInstanceTypes {
	return s.InstanceTypes
}

func (s *DescribeAvailableInstanceTypesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeAvailableInstanceTypesResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeAvailableInstanceTypesResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeAvailableInstanceTypesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeAvailableInstanceTypesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeAvailableInstanceTypesResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeAvailableInstanceTypesResponseBody) SetCode(v string) *DescribeAvailableInstanceTypesResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeAvailableInstanceTypesResponseBody) SetInstanceTypes(v *DescribeAvailableInstanceTypesResponseBodyInstanceTypes) *DescribeAvailableInstanceTypesResponseBody {
	s.InstanceTypes = v
	return s
}

func (s *DescribeAvailableInstanceTypesResponseBody) SetMessage(v string) *DescribeAvailableInstanceTypesResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeAvailableInstanceTypesResponseBody) SetPageNumber(v int32) *DescribeAvailableInstanceTypesResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeAvailableInstanceTypesResponseBody) SetPageSize(v int32) *DescribeAvailableInstanceTypesResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeAvailableInstanceTypesResponseBody) SetRequestId(v string) *DescribeAvailableInstanceTypesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeAvailableInstanceTypesResponseBody) SetSuccess(v bool) *DescribeAvailableInstanceTypesResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeAvailableInstanceTypesResponseBody) SetTotalCount(v int32) *DescribeAvailableInstanceTypesResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeAvailableInstanceTypesResponseBody) Validate() error {
	if s.InstanceTypes != nil {
		if err := s.InstanceTypes.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeAvailableInstanceTypesResponseBodyInstanceTypes struct {
	InstanceType []*string `json:"instanceType,omitempty" xml:"instanceType,omitempty" type:"Repeated"`
}

func (s DescribeAvailableInstanceTypesResponseBodyInstanceTypes) String() string {
	return dara.Prettify(s)
}

func (s DescribeAvailableInstanceTypesResponseBodyInstanceTypes) GoString() string {
	return s.String()
}

func (s *DescribeAvailableInstanceTypesResponseBodyInstanceTypes) GetInstanceType() []*string {
	return s.InstanceType
}

func (s *DescribeAvailableInstanceTypesResponseBodyInstanceTypes) SetInstanceType(v []*string) *DescribeAvailableInstanceTypesResponseBodyInstanceTypes {
	s.InstanceType = v
	return s
}

func (s *DescribeAvailableInstanceTypesResponseBodyInstanceTypes) Validate() error {
	return dara.Validate(s)
}
