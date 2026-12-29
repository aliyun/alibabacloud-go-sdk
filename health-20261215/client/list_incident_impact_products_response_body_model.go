// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentImpactProductsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *ListIncidentImpactProductsResponseBody
	GetCode() *int32
	SetData(v []*ListIncidentImpactProductsResponseBodyData) *ListIncidentImpactProductsResponseBody
	GetData() []*ListIncidentImpactProductsResponseBodyData
	SetMessage(v string) *ListIncidentImpactProductsResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListIncidentImpactProductsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListIncidentImpactProductsResponseBody
	GetSuccess() *bool
}

type ListIncidentImpactProductsResponseBody struct {
	Code *int32 `json:"Code,omitempty" xml:"Code,omitempty"`
	// 影响产品列表
	Data      []*ListIncidentImpactProductsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	Message   *string                                       `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId *string                                       `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool                                         `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListIncidentImpactProductsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentImpactProductsResponseBody) GoString() string {
	return s.String()
}

func (s *ListIncidentImpactProductsResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *ListIncidentImpactProductsResponseBody) GetData() []*ListIncidentImpactProductsResponseBodyData {
	return s.Data
}

func (s *ListIncidentImpactProductsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListIncidentImpactProductsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListIncidentImpactProductsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListIncidentImpactProductsResponseBody) SetCode(v int32) *ListIncidentImpactProductsResponseBody {
	s.Code = &v
	return s
}

func (s *ListIncidentImpactProductsResponseBody) SetData(v []*ListIncidentImpactProductsResponseBodyData) *ListIncidentImpactProductsResponseBody {
	s.Data = v
	return s
}

func (s *ListIncidentImpactProductsResponseBody) SetMessage(v string) *ListIncidentImpactProductsResponseBody {
	s.Message = &v
	return s
}

func (s *ListIncidentImpactProductsResponseBody) SetRequestId(v string) *ListIncidentImpactProductsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListIncidentImpactProductsResponseBody) SetSuccess(v bool) *ListIncidentImpactProductsResponseBody {
	s.Success = &v
	return s
}

func (s *ListIncidentImpactProductsResponseBody) Validate() error {
	if s.Data != nil {
		for _, item := range s.Data {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListIncidentImpactProductsResponseBodyData struct {
	ProductCode *string                                                `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	ProductName *ListIncidentImpactProductsResponseBodyDataProductName `json:"ProductName,omitempty" xml:"ProductName,omitempty" type:"Struct"`
}

func (s ListIncidentImpactProductsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentImpactProductsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListIncidentImpactProductsResponseBodyData) GetProductCode() *string {
	return s.ProductCode
}

func (s *ListIncidentImpactProductsResponseBodyData) GetProductName() *ListIncidentImpactProductsResponseBodyDataProductName {
	return s.ProductName
}

func (s *ListIncidentImpactProductsResponseBodyData) SetProductCode(v string) *ListIncidentImpactProductsResponseBodyData {
	s.ProductCode = &v
	return s
}

func (s *ListIncidentImpactProductsResponseBodyData) SetProductName(v *ListIncidentImpactProductsResponseBodyDataProductName) *ListIncidentImpactProductsResponseBodyData {
	s.ProductName = v
	return s
}

func (s *ListIncidentImpactProductsResponseBodyData) Validate() error {
	if s.ProductName != nil {
		if err := s.ProductName.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListIncidentImpactProductsResponseBodyDataProductName struct {
	En *string `json:"En,omitempty" xml:"En,omitempty"`
	Zh *string `json:"Zh,omitempty" xml:"Zh,omitempty"`
}

func (s ListIncidentImpactProductsResponseBodyDataProductName) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentImpactProductsResponseBodyDataProductName) GoString() string {
	return s.String()
}

func (s *ListIncidentImpactProductsResponseBodyDataProductName) GetEn() *string {
	return s.En
}

func (s *ListIncidentImpactProductsResponseBodyDataProductName) GetZh() *string {
	return s.Zh
}

func (s *ListIncidentImpactProductsResponseBodyDataProductName) SetEn(v string) *ListIncidentImpactProductsResponseBodyDataProductName {
	s.En = &v
	return s
}

func (s *ListIncidentImpactProductsResponseBodyDataProductName) SetZh(v string) *ListIncidentImpactProductsResponseBodyDataProductName {
	s.Zh = &v
	return s
}

func (s *ListIncidentImpactProductsResponseBodyDataProductName) Validate() error {
	return dara.Validate(s)
}
