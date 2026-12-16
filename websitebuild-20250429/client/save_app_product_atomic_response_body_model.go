// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveAppProductAtomicResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *SaveAppProductAtomicResponseBody
	GetCode() *string
	SetData(v *SaveAppProductAtomicResponseBodyData) *SaveAppProductAtomicResponseBody
	GetData() *SaveAppProductAtomicResponseBodyData
	SetMessage(v string) *SaveAppProductAtomicResponseBody
	GetMessage() *string
	SetRequestId(v string) *SaveAppProductAtomicResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *SaveAppProductAtomicResponseBody
	GetSuccess() *bool
}

type SaveAppProductAtomicResponseBody struct {
	// The error code returned when the request fails.
	//
	// example:
	//
	// SITE_ACCESS_DENIED
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The result of saving the product, its categories, and its specifications in a single transaction.
	Data *SaveAppProductAtomicResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The error message returned when the request fails.
	//
	// example:
	//
	// No permissions to access the target site
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The unique identifier of the request. You can use this ID for troubleshooting.
	//
	// example:
	//
	// 2BF206B1-8ACB-48D1-9578-3BEF56881FC9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful. For batch operations, also check the processing result of each record.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s SaveAppProductAtomicResponseBody) String() string {
	return dara.Prettify(s)
}

func (s SaveAppProductAtomicResponseBody) GoString() string {
	return s.String()
}

func (s *SaveAppProductAtomicResponseBody) GetCode() *string {
	return s.Code
}

func (s *SaveAppProductAtomicResponseBody) GetData() *SaveAppProductAtomicResponseBodyData {
	return s.Data
}

func (s *SaveAppProductAtomicResponseBody) GetMessage() *string {
	return s.Message
}

func (s *SaveAppProductAtomicResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *SaveAppProductAtomicResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *SaveAppProductAtomicResponseBody) SetCode(v string) *SaveAppProductAtomicResponseBody {
	s.Code = &v
	return s
}

func (s *SaveAppProductAtomicResponseBody) SetData(v *SaveAppProductAtomicResponseBodyData) *SaveAppProductAtomicResponseBody {
	s.Data = v
	return s
}

func (s *SaveAppProductAtomicResponseBody) SetMessage(v string) *SaveAppProductAtomicResponseBody {
	s.Message = &v
	return s
}

func (s *SaveAppProductAtomicResponseBody) SetRequestId(v string) *SaveAppProductAtomicResponseBody {
	s.RequestId = &v
	return s
}

func (s *SaveAppProductAtomicResponseBody) SetSuccess(v bool) *SaveAppProductAtomicResponseBody {
	s.Success = &v
	return s
}

func (s *SaveAppProductAtomicResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SaveAppProductAtomicResponseBodyData struct {
	// Indicates whether a record was created.
	//
	// example:
	//
	// true
	Created *bool `json:"Created,omitempty" xml:"Created,omitempty"`
	// The saved product main record.
	//
	// example:
	//
	// {"id":"c45ac3e8-e885-4b8f-91c9-b5b9a3103c21","title":"Recycled paper bag","slug":"paper-bag","status":"draft","revision":3}
	Product map[string]interface{} `json:"Product,omitempty" xml:"Product,omitempty"`
	// The product-category association records returned in this save operation.
	ProductCategoryLinks []map[string]interface{} `json:"ProductCategoryLinks,omitempty" xml:"ProductCategoryLinks,omitempty" type:"Repeated"`
	// The SKU records returned in this save operation.
	ProductSkus []map[string]interface{} `json:"ProductSkus,omitempty" xml:"ProductSkus,omitempty" type:"Repeated"`
	// The record version number after the operation is completed. You can use this version number for the next version check.
	//
	// example:
	//
	// 3
	Revision *int64 `json:"Revision,omitempty" xml:"Revision,omitempty"`
}

func (s SaveAppProductAtomicResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s SaveAppProductAtomicResponseBodyData) GoString() string {
	return s.String()
}

func (s *SaveAppProductAtomicResponseBodyData) GetCreated() *bool {
	return s.Created
}

func (s *SaveAppProductAtomicResponseBodyData) GetProduct() map[string]interface{} {
	return s.Product
}

func (s *SaveAppProductAtomicResponseBodyData) GetProductCategoryLinks() []map[string]interface{} {
	return s.ProductCategoryLinks
}

func (s *SaveAppProductAtomicResponseBodyData) GetProductSkus() []map[string]interface{} {
	return s.ProductSkus
}

func (s *SaveAppProductAtomicResponseBodyData) GetRevision() *int64 {
	return s.Revision
}

func (s *SaveAppProductAtomicResponseBodyData) SetCreated(v bool) *SaveAppProductAtomicResponseBodyData {
	s.Created = &v
	return s
}

func (s *SaveAppProductAtomicResponseBodyData) SetProduct(v map[string]interface{}) *SaveAppProductAtomicResponseBodyData {
	s.Product = v
	return s
}

func (s *SaveAppProductAtomicResponseBodyData) SetProductCategoryLinks(v []map[string]interface{}) *SaveAppProductAtomicResponseBodyData {
	s.ProductCategoryLinks = v
	return s
}

func (s *SaveAppProductAtomicResponseBodyData) SetProductSkus(v []map[string]interface{}) *SaveAppProductAtomicResponseBodyData {
	s.ProductSkus = v
	return s
}

func (s *SaveAppProductAtomicResponseBodyData) SetRevision(v int64) *SaveAppProductAtomicResponseBodyData {
	s.Revision = &v
	return s
}

func (s *SaveAppProductAtomicResponseBodyData) Validate() error {
	return dara.Validate(s)
}
