// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeInfrastructuresResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeInfrastructuresResponseBody
	GetCode() *string
	SetInfrastructures(v *DescribeInfrastructuresResponseBodyInfrastructures) *DescribeInfrastructuresResponseBody
	GetInfrastructures() *DescribeInfrastructuresResponseBodyInfrastructures
	SetMessage(v string) *DescribeInfrastructuresResponseBody
	GetMessage() *string
	SetPageNumber(v int32) *DescribeInfrastructuresResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *DescribeInfrastructuresResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *DescribeInfrastructuresResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeInfrastructuresResponseBody
	GetSuccess() *bool
	SetTotalCount(v int32) *DescribeInfrastructuresResponseBody
	GetTotalCount() *int32
}

type DescribeInfrastructuresResponseBody struct {
	// The status code.
	//
	// example:
	//
	// 200
	Code            *string                                             `json:"Code,omitempty" xml:"Code,omitempty"`
	Infrastructures *DescribeInfrastructuresResponseBodyInfrastructures `json:"Infrastructures,omitempty" xml:"Infrastructures,omitempty" type:"Struct"`
	// The error message.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The page number.
	//
	// example:
	//
	// 2
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 32AC7E7F-5484-548D-8D3F-905238B75080
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 1
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeInfrastructuresResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeInfrastructuresResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeInfrastructuresResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeInfrastructuresResponseBody) GetInfrastructures() *DescribeInfrastructuresResponseBodyInfrastructures {
	return s.Infrastructures
}

func (s *DescribeInfrastructuresResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeInfrastructuresResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *DescribeInfrastructuresResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeInfrastructuresResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeInfrastructuresResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeInfrastructuresResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *DescribeInfrastructuresResponseBody) SetCode(v string) *DescribeInfrastructuresResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeInfrastructuresResponseBody) SetInfrastructures(v *DescribeInfrastructuresResponseBodyInfrastructures) *DescribeInfrastructuresResponseBody {
	s.Infrastructures = v
	return s
}

func (s *DescribeInfrastructuresResponseBody) SetMessage(v string) *DescribeInfrastructuresResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeInfrastructuresResponseBody) SetPageNumber(v int32) *DescribeInfrastructuresResponseBody {
	s.PageNumber = &v
	return s
}

func (s *DescribeInfrastructuresResponseBody) SetPageSize(v int32) *DescribeInfrastructuresResponseBody {
	s.PageSize = &v
	return s
}

func (s *DescribeInfrastructuresResponseBody) SetRequestId(v string) *DescribeInfrastructuresResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeInfrastructuresResponseBody) SetSuccess(v bool) *DescribeInfrastructuresResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeInfrastructuresResponseBody) SetTotalCount(v int32) *DescribeInfrastructuresResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeInfrastructuresResponseBody) Validate() error {
	if s.Infrastructures != nil {
		if err := s.Infrastructures.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeInfrastructuresResponseBodyInfrastructures struct {
	Infrastructure []*DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure `json:"infrastructure,omitempty" xml:"infrastructure,omitempty" type:"Repeated"`
}

func (s DescribeInfrastructuresResponseBodyInfrastructures) String() string {
	return dara.Prettify(s)
}

func (s DescribeInfrastructuresResponseBodyInfrastructures) GoString() string {
	return s.String()
}

func (s *DescribeInfrastructuresResponseBodyInfrastructures) GetInfrastructure() []*DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure {
	return s.Infrastructure
}

func (s *DescribeInfrastructuresResponseBodyInfrastructures) SetInfrastructure(v []*DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure) *DescribeInfrastructuresResponseBodyInfrastructures {
	s.Infrastructure = v
	return s
}

func (s *DescribeInfrastructuresResponseBodyInfrastructures) Validate() error {
	if s.Infrastructure != nil {
		for _, item := range s.Infrastructure {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure struct {
	Errno            *string `json:"Errno,omitempty" xml:"Errno,omitempty"`
	InfrastructureId *string `json:"InfrastructureId,omitempty" xml:"InfrastructureId,omitempty"`
	IpAddress        *string `json:"IpAddress,omitempty" xml:"IpAddress,omitempty"`
	Name             *string `json:"Name,omitempty" xml:"Name,omitempty"`
	Status           *string `json:"Status,omitempty" xml:"Status,omitempty"`
	Type             *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure) String() string {
	return dara.Prettify(s)
}

func (s DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure) GoString() string {
	return s.String()
}

func (s *DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure) GetErrno() *string {
	return s.Errno
}

func (s *DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure) GetInfrastructureId() *string {
	return s.InfrastructureId
}

func (s *DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure) GetIpAddress() *string {
	return s.IpAddress
}

func (s *DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure) GetName() *string {
	return s.Name
}

func (s *DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure) GetStatus() *string {
	return s.Status
}

func (s *DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure) GetType() *string {
	return s.Type
}

func (s *DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure) SetErrno(v string) *DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure {
	s.Errno = &v
	return s
}

func (s *DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure) SetInfrastructureId(v string) *DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure {
	s.InfrastructureId = &v
	return s
}

func (s *DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure) SetIpAddress(v string) *DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure {
	s.IpAddress = &v
	return s
}

func (s *DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure) SetName(v string) *DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure {
	s.Name = &v
	return s
}

func (s *DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure) SetStatus(v string) *DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure {
	s.Status = &v
	return s
}

func (s *DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure) SetType(v string) *DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure {
	s.Type = &v
	return s
}

func (s *DescribeInfrastructuresResponseBodyInfrastructuresInfrastructure) Validate() error {
	return dara.Validate(s)
}
