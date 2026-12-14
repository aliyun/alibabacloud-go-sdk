// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListProductsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *ListProductsResponseBody
	GetCode() *int32
	SetData(v []*ListProductsResponseBodyData) *ListProductsResponseBody
	GetData() []*ListProductsResponseBodyData
	SetMessage(v string) *ListProductsResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListProductsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListProductsResponseBody
	GetSuccess() *bool
}

type ListProductsResponseBody struct {
	Code      *int32                          `json:"Code,omitempty" xml:"Code,omitempty"`
	Data      []*ListProductsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	Message   *string                         `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId *string                         `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool                           `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListProductsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListProductsResponseBody) GoString() string {
	return s.String()
}

func (s *ListProductsResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *ListProductsResponseBody) GetData() []*ListProductsResponseBodyData {
	return s.Data
}

func (s *ListProductsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListProductsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListProductsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListProductsResponseBody) SetCode(v int32) *ListProductsResponseBody {
	s.Code = &v
	return s
}

func (s *ListProductsResponseBody) SetData(v []*ListProductsResponseBodyData) *ListProductsResponseBody {
	s.Data = v
	return s
}

func (s *ListProductsResponseBody) SetMessage(v string) *ListProductsResponseBody {
	s.Message = &v
	return s
}

func (s *ListProductsResponseBody) SetRequestId(v string) *ListProductsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListProductsResponseBody) SetSuccess(v bool) *ListProductsResponseBody {
	s.Success = &v
	return s
}

func (s *ListProductsResponseBody) Validate() error {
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

type ListProductsResponseBodyData struct {
	OrderNumber     *int32                               `json:"OrderNumber,omitempty" xml:"OrderNumber,omitempty"`
	Roots           []*ListProductsResponseBodyDataRoots `json:"Roots,omitempty" xml:"Roots,omitempty" type:"Repeated"`
	TopCategoryId   *int64                               `json:"TopCategoryId,omitempty" xml:"TopCategoryId,omitempty"`
	TopCategoryName *string                              `json:"TopCategoryName,omitempty" xml:"TopCategoryName,omitempty"`
}

func (s ListProductsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListProductsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListProductsResponseBodyData) GetOrderNumber() *int32 {
	return s.OrderNumber
}

func (s *ListProductsResponseBodyData) GetRoots() []*ListProductsResponseBodyDataRoots {
	return s.Roots
}

func (s *ListProductsResponseBodyData) GetTopCategoryId() *int64 {
	return s.TopCategoryId
}

func (s *ListProductsResponseBodyData) GetTopCategoryName() *string {
	return s.TopCategoryName
}

func (s *ListProductsResponseBodyData) SetOrderNumber(v int32) *ListProductsResponseBodyData {
	s.OrderNumber = &v
	return s
}

func (s *ListProductsResponseBodyData) SetRoots(v []*ListProductsResponseBodyDataRoots) *ListProductsResponseBodyData {
	s.Roots = v
	return s
}

func (s *ListProductsResponseBodyData) SetTopCategoryId(v int64) *ListProductsResponseBodyData {
	s.TopCategoryId = &v
	return s
}

func (s *ListProductsResponseBodyData) SetTopCategoryName(v string) *ListProductsResponseBodyData {
	s.TopCategoryName = &v
	return s
}

func (s *ListProductsResponseBodyData) Validate() error {
	if s.Roots != nil {
		for _, item := range s.Roots {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListProductsResponseBodyDataRoots struct {
	CategoryId   *int64  `json:"CategoryId,omitempty" xml:"CategoryId,omitempty"`
	CategoryName *string `json:"CategoryName,omitempty" xml:"CategoryName,omitempty"`
}

func (s ListProductsResponseBodyDataRoots) String() string {
	return dara.Prettify(s)
}

func (s ListProductsResponseBodyDataRoots) GoString() string {
	return s.String()
}

func (s *ListProductsResponseBodyDataRoots) GetCategoryId() *int64 {
	return s.CategoryId
}

func (s *ListProductsResponseBodyDataRoots) GetCategoryName() *string {
	return s.CategoryName
}

func (s *ListProductsResponseBodyDataRoots) SetCategoryId(v int64) *ListProductsResponseBodyDataRoots {
	s.CategoryId = &v
	return s
}

func (s *ListProductsResponseBodyDataRoots) SetCategoryName(v string) *ListProductsResponseBodyDataRoots {
	s.CategoryName = &v
	return s
}

func (s *ListProductsResponseBodyDataRoots) Validate() error {
	return dara.Validate(s)
}
