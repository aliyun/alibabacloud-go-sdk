// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSupportedProductsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *ListSupportedProductsResponseBody
	GetCode() *int32
	SetData(v []*ListSupportedProductsResponseBodyData) *ListSupportedProductsResponseBody
	GetData() []*ListSupportedProductsResponseBodyData
	SetMessage(v string) *ListSupportedProductsResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListSupportedProductsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListSupportedProductsResponseBody
	GetSuccess() *bool
}

type ListSupportedProductsResponseBody struct {
	Code *int32 `json:"Code,omitempty" xml:"Code,omitempty"`
	// 产品数据集
	Data      []*ListSupportedProductsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	Message   *string                                  `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId *string                                  `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool                                    `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListSupportedProductsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSupportedProductsResponseBody) GoString() string {
	return s.String()
}

func (s *ListSupportedProductsResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *ListSupportedProductsResponseBody) GetData() []*ListSupportedProductsResponseBodyData {
	return s.Data
}

func (s *ListSupportedProductsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListSupportedProductsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSupportedProductsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListSupportedProductsResponseBody) SetCode(v int32) *ListSupportedProductsResponseBody {
	s.Code = &v
	return s
}

func (s *ListSupportedProductsResponseBody) SetData(v []*ListSupportedProductsResponseBodyData) *ListSupportedProductsResponseBody {
	s.Data = v
	return s
}

func (s *ListSupportedProductsResponseBody) SetMessage(v string) *ListSupportedProductsResponseBody {
	s.Message = &v
	return s
}

func (s *ListSupportedProductsResponseBody) SetRequestId(v string) *ListSupportedProductsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSupportedProductsResponseBody) SetSuccess(v bool) *ListSupportedProductsResponseBody {
	s.Success = &v
	return s
}

func (s *ListSupportedProductsResponseBody) Validate() error {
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

type ListSupportedProductsResponseBodyData struct {
	ProductCode *string                                           `json:"ProductCode,omitempty" xml:"ProductCode,omitempty"`
	ProductName *ListSupportedProductsResponseBodyDataProductName `json:"ProductName,omitempty" xml:"ProductName,omitempty" type:"Struct"`
}

func (s ListSupportedProductsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListSupportedProductsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListSupportedProductsResponseBodyData) GetProductCode() *string {
	return s.ProductCode
}

func (s *ListSupportedProductsResponseBodyData) GetProductName() *ListSupportedProductsResponseBodyDataProductName {
	return s.ProductName
}

func (s *ListSupportedProductsResponseBodyData) SetProductCode(v string) *ListSupportedProductsResponseBodyData {
	s.ProductCode = &v
	return s
}

func (s *ListSupportedProductsResponseBodyData) SetProductName(v *ListSupportedProductsResponseBodyDataProductName) *ListSupportedProductsResponseBodyData {
	s.ProductName = v
	return s
}

func (s *ListSupportedProductsResponseBodyData) Validate() error {
	if s.ProductName != nil {
		if err := s.ProductName.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListSupportedProductsResponseBodyDataProductName struct {
	En *string `json:"En,omitempty" xml:"En,omitempty"`
	Zh *string `json:"Zh,omitempty" xml:"Zh,omitempty"`
}

func (s ListSupportedProductsResponseBodyDataProductName) String() string {
	return dara.Prettify(s)
}

func (s ListSupportedProductsResponseBodyDataProductName) GoString() string {
	return s.String()
}

func (s *ListSupportedProductsResponseBodyDataProductName) GetEn() *string {
	return s.En
}

func (s *ListSupportedProductsResponseBodyDataProductName) GetZh() *string {
	return s.Zh
}

func (s *ListSupportedProductsResponseBodyDataProductName) SetEn(v string) *ListSupportedProductsResponseBodyDataProductName {
	s.En = &v
	return s
}

func (s *ListSupportedProductsResponseBodyDataProductName) SetZh(v string) *ListSupportedProductsResponseBodyDataProductName {
	s.Zh = &v
	return s
}

func (s *ListSupportedProductsResponseBodyDataProductName) Validate() error {
	return dara.Validate(s)
}
