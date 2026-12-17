// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeMetricUnitListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *DescribeMetricUnitListResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeMetricUnitListResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeMetricUnitListResponseBody
	GetRequestId() *string
	SetResult(v []*DescribeMetricUnitListResponseBodyResult) *DescribeMetricUnitListResponseBody
	GetResult() []*DescribeMetricUnitListResponseBodyResult
	SetSuccess(v bool) *DescribeMetricUnitListResponseBody
	GetSuccess() *bool
}

type DescribeMetricUnitListResponseBody struct {
	// The status code. A value of 200 indicates success.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The response message.
	//
	// example:
	//
	// success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 131DD9C8-9A32-4428-AD2E-4E3013B6E3A7
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The returned result.
	Result []*DescribeMetricUnitListResponseBodyResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Repeated"`
	// Indicates whether the operation is successful. Valid values:
	//
	// - true: Successful.
	//
	// - false: Failed.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeMetricUnitListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeMetricUnitListResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeMetricUnitListResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeMetricUnitListResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeMetricUnitListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeMetricUnitListResponseBody) GetResult() []*DescribeMetricUnitListResponseBodyResult {
	return s.Result
}

func (s *DescribeMetricUnitListResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeMetricUnitListResponseBody) SetCode(v string) *DescribeMetricUnitListResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeMetricUnitListResponseBody) SetMessage(v string) *DescribeMetricUnitListResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeMetricUnitListResponseBody) SetRequestId(v string) *DescribeMetricUnitListResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeMetricUnitListResponseBody) SetResult(v []*DescribeMetricUnitListResponseBodyResult) *DescribeMetricUnitListResponseBody {
	s.Result = v
	return s
}

func (s *DescribeMetricUnitListResponseBody) SetSuccess(v bool) *DescribeMetricUnitListResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeMetricUnitListResponseBody) Validate() error {
	if s.Result != nil {
		for _, item := range s.Result {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeMetricUnitListResponseBodyResult struct {
	// The conversion relationships supported by the current metric unit. The key is the name of the target unit, and the value is the numerical conversion factor. Divide the value in the current unit by this factor to obtain the value in the target unit.
	//
	// example:
	//
	// {"s":1.0,"minute":60.0}
	Conversions map[string]interface{} `json:"Conversions,omitempty" xml:"Conversions,omitempty"`
	// The description.
	Description *DescribeMetricUnitListResponseBodyResultDescription `json:"Description,omitempty" xml:"Description,omitempty" type:"Struct"`
	// The name.
	//
	// example:
	//
	// Name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s DescribeMetricUnitListResponseBodyResult) String() string {
	return dara.Prettify(s)
}

func (s DescribeMetricUnitListResponseBodyResult) GoString() string {
	return s.String()
}

func (s *DescribeMetricUnitListResponseBodyResult) GetConversions() map[string]interface{} {
	return s.Conversions
}

func (s *DescribeMetricUnitListResponseBodyResult) GetDescription() *DescribeMetricUnitListResponseBodyResultDescription {
	return s.Description
}

func (s *DescribeMetricUnitListResponseBodyResult) GetName() *string {
	return s.Name
}

func (s *DescribeMetricUnitListResponseBodyResult) SetConversions(v map[string]interface{}) *DescribeMetricUnitListResponseBodyResult {
	s.Conversions = v
	return s
}

func (s *DescribeMetricUnitListResponseBodyResult) SetDescription(v *DescribeMetricUnitListResponseBodyResultDescription) *DescribeMetricUnitListResponseBodyResult {
	s.Description = v
	return s
}

func (s *DescribeMetricUnitListResponseBodyResult) SetName(v string) *DescribeMetricUnitListResponseBodyResult {
	s.Name = &v
	return s
}

func (s *DescribeMetricUnitListResponseBodyResult) Validate() error {
	if s.Description != nil {
		if err := s.Description.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeMetricUnitListResponseBodyResultDescription struct {
	// The Chinese description.
	//
	// example:
	//
	// 秒
	Cn *string `json:"Cn,omitempty" xml:"Cn,omitempty"`
	// The Chinese display name.
	//
	// example:
	//
	// 是
	DisplayNameCn *string `json:"DisplayNameCn,omitempty" xml:"DisplayNameCn,omitempty"`
	// The English description.
	//
	// example:
	//
	// second
	En *string `json:"En,omitempty" xml:"En,omitempty"`
}

func (s DescribeMetricUnitListResponseBodyResultDescription) String() string {
	return dara.Prettify(s)
}

func (s DescribeMetricUnitListResponseBodyResultDescription) GoString() string {
	return s.String()
}

func (s *DescribeMetricUnitListResponseBodyResultDescription) GetCn() *string {
	return s.Cn
}

func (s *DescribeMetricUnitListResponseBodyResultDescription) GetDisplayNameCn() *string {
	return s.DisplayNameCn
}

func (s *DescribeMetricUnitListResponseBodyResultDescription) GetEn() *string {
	return s.En
}

func (s *DescribeMetricUnitListResponseBodyResultDescription) SetCn(v string) *DescribeMetricUnitListResponseBodyResultDescription {
	s.Cn = &v
	return s
}

func (s *DescribeMetricUnitListResponseBodyResultDescription) SetDisplayNameCn(v string) *DescribeMetricUnitListResponseBodyResultDescription {
	s.DisplayNameCn = &v
	return s
}

func (s *DescribeMetricUnitListResponseBodyResultDescription) SetEn(v string) *DescribeMetricUnitListResponseBodyResultDescription {
	s.En = &v
	return s
}

func (s *DescribeMetricUnitListResponseBodyResultDescription) Validate() error {
	return dara.Validate(s)
}
