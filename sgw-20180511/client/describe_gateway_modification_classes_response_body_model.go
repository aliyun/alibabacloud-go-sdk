// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayModificationClassesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeGatewayModificationClassesResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeGatewayModificationClassesResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeGatewayModificationClassesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeGatewayModificationClassesResponseBody
	GetSuccess() *bool
	SetTargetGatewayClasses(v *DescribeGatewayModificationClassesResponseBodyTargetGatewayClasses) *DescribeGatewayModificationClassesResponseBody
	GetTargetGatewayClasses() *DescribeGatewayModificationClassesResponseBodyTargetGatewayClasses
}

type DescribeGatewayModificationClassesResponseBody struct {
	// The status code. A status code of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The description of the request result.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// FA8951CC-A534-425D-8705-F9A5CF9FD555
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success              *bool                                                               `json:"Success,omitempty" xml:"Success,omitempty"`
	TargetGatewayClasses *DescribeGatewayModificationClassesResponseBodyTargetGatewayClasses `json:"TargetGatewayClasses,omitempty" xml:"TargetGatewayClasses,omitempty" type:"Struct"`
}

func (s DescribeGatewayModificationClassesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayModificationClassesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeGatewayModificationClassesResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeGatewayModificationClassesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeGatewayModificationClassesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeGatewayModificationClassesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeGatewayModificationClassesResponseBody) GetTargetGatewayClasses() *DescribeGatewayModificationClassesResponseBodyTargetGatewayClasses {
	return s.TargetGatewayClasses
}

func (s *DescribeGatewayModificationClassesResponseBody) SetCode(v string) *DescribeGatewayModificationClassesResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeGatewayModificationClassesResponseBody) SetMessage(v string) *DescribeGatewayModificationClassesResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeGatewayModificationClassesResponseBody) SetRequestId(v string) *DescribeGatewayModificationClassesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeGatewayModificationClassesResponseBody) SetSuccess(v bool) *DescribeGatewayModificationClassesResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeGatewayModificationClassesResponseBody) SetTargetGatewayClasses(v *DescribeGatewayModificationClassesResponseBodyTargetGatewayClasses) *DescribeGatewayModificationClassesResponseBody {
	s.TargetGatewayClasses = v
	return s
}

func (s *DescribeGatewayModificationClassesResponseBody) Validate() error {
	if s.TargetGatewayClasses != nil {
		if err := s.TargetGatewayClasses.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeGatewayModificationClassesResponseBodyTargetGatewayClasses struct {
	TargetGatewayClass []*DescribeGatewayModificationClassesResponseBodyTargetGatewayClassesTargetGatewayClass `json:"TargetGatewayClass,omitempty" xml:"TargetGatewayClass,omitempty" type:"Repeated"`
}

func (s DescribeGatewayModificationClassesResponseBodyTargetGatewayClasses) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayModificationClassesResponseBodyTargetGatewayClasses) GoString() string {
	return s.String()
}

func (s *DescribeGatewayModificationClassesResponseBodyTargetGatewayClasses) GetTargetGatewayClass() []*DescribeGatewayModificationClassesResponseBodyTargetGatewayClassesTargetGatewayClass {
	return s.TargetGatewayClass
}

func (s *DescribeGatewayModificationClassesResponseBodyTargetGatewayClasses) SetTargetGatewayClass(v []*DescribeGatewayModificationClassesResponseBodyTargetGatewayClassesTargetGatewayClass) *DescribeGatewayModificationClassesResponseBodyTargetGatewayClasses {
	s.TargetGatewayClass = v
	return s
}

func (s *DescribeGatewayModificationClassesResponseBodyTargetGatewayClasses) Validate() error {
	if s.TargetGatewayClass != nil {
		for _, item := range s.TargetGatewayClass {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeGatewayModificationClassesResponseBodyTargetGatewayClassesTargetGatewayClass struct {
	GatewayClass *string `json:"GatewayClass,omitempty" xml:"GatewayClass,omitempty"`
	IsAvailable  *bool   `json:"IsAvailable,omitempty" xml:"IsAvailable,omitempty"`
}

func (s DescribeGatewayModificationClassesResponseBodyTargetGatewayClassesTargetGatewayClass) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayModificationClassesResponseBodyTargetGatewayClassesTargetGatewayClass) GoString() string {
	return s.String()
}

func (s *DescribeGatewayModificationClassesResponseBodyTargetGatewayClassesTargetGatewayClass) GetGatewayClass() *string {
	return s.GatewayClass
}

func (s *DescribeGatewayModificationClassesResponseBodyTargetGatewayClassesTargetGatewayClass) GetIsAvailable() *bool {
	return s.IsAvailable
}

func (s *DescribeGatewayModificationClassesResponseBodyTargetGatewayClassesTargetGatewayClass) SetGatewayClass(v string) *DescribeGatewayModificationClassesResponseBodyTargetGatewayClassesTargetGatewayClass {
	s.GatewayClass = &v
	return s
}

func (s *DescribeGatewayModificationClassesResponseBodyTargetGatewayClassesTargetGatewayClass) SetIsAvailable(v bool) *DescribeGatewayModificationClassesResponseBodyTargetGatewayClassesTargetGatewayClass {
	s.IsAvailable = &v
	return s
}

func (s *DescribeGatewayModificationClassesResponseBodyTargetGatewayClassesTargetGatewayClass) Validate() error {
	return dara.Validate(s)
}
