// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveAppProductAtomicRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *SaveAppProductAtomicRequest
	GetBizId() *string
	SetCategoryIds(v []*string) *SaveAppProductAtomicRequest
	GetCategoryIds() []*string
	SetClientToken(v string) *SaveAppProductAtomicRequest
	GetClientToken() *string
	SetExpectedRevision(v int64) *SaveAppProductAtomicRequest
	GetExpectedRevision() *int64
	SetExternalSyncKey(v string) *SaveAppProductAtomicRequest
	GetExternalSyncKey() *string
	SetProduct(v map[string]interface{}) *SaveAppProductAtomicRequest
	GetProduct() map[string]interface{}
	SetProductId(v string) *SaveAppProductAtomicRequest
	GetProductId() *string
	SetSkus(v []map[string]interface{}) *SaveAppProductAtomicRequest
	GetSkus() []map[string]interface{}
	SetSyncMode(v string) *SaveAppProductAtomicRequest
	GetSyncMode() *string
}

type SaveAppProductAtomicRequest struct {
	// The business ID of the target site. Use a site that the current account has permissions to manage and where the standard CMS is initialized.
	//
	// example:
	//
	// WS20261215090000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The list of category UUIDs to associate with the product.
	CategoryIds []*string `json:"CategoryIds,omitempty" xml:"CategoryIds,omitempty" type:"Repeated"`
	// The idempotency token used to identify the same creation request. Keep the token and request content unchanged during retries.
	//
	// example:
	//
	// catalog-001-create-01
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// Required when modifying a versioned record. Use the revision returned when reading the record. If a version conflict occurs, re-read the record first.
	//
	// example:
	//
	// 2
	ExpectedRevision *int64 `json:"ExpectedRevision,omitempty" xml:"ExpectedRevision,omitempty"`
	// The synchronization identifier of the product in the external system, used for subsequent lookups by business key.
	//
	// example:
	//
	// catalog-001
	ExternalSyncKey *string `json:"ExternalSyncKey,omitempty" xml:"ExternalSyncKey,omitempty"`
	// The writable fields of the product primary record. When creating a product, provide at least the title and slug.
	//
	// example:
	//
	// {"title":"Recycled paper bag","slug":"paper-bag","status":"draft"}
	Product map[string]interface{} `json:"Product,omitempty" xml:"Product,omitempty"`
	// The UUID of the product to update. Provide this parameter along with ExpectedRevision when updating a product. Omit both parameters when creating a product.
	//
	// example:
	//
	// c45ac3e8-e885-4b8f-91c9-b5b9a3103c21
	ProductId *string `json:"ProductId,omitempty" xml:"ProductId,omitempty"`
	// The product specification details. Each object describes a SKU and uses fields such as sku_code, spec_key, and price.
	Skus []map[string]interface{} `json:"Skus,omitempty" xml:"Skus,omitempty" type:"Repeated"`
	// The synchronization mode for child items. Use patch_children for partial updates and replace_children for full replacements. Provide all child items when performing a full replacement.
	//
	// example:
	//
	// patch_children
	SyncMode *string `json:"SyncMode,omitempty" xml:"SyncMode,omitempty"`
}

func (s SaveAppProductAtomicRequest) String() string {
	return dara.Prettify(s)
}

func (s SaveAppProductAtomicRequest) GoString() string {
	return s.String()
}

func (s *SaveAppProductAtomicRequest) GetBizId() *string {
	return s.BizId
}

func (s *SaveAppProductAtomicRequest) GetCategoryIds() []*string {
	return s.CategoryIds
}

func (s *SaveAppProductAtomicRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *SaveAppProductAtomicRequest) GetExpectedRevision() *int64 {
	return s.ExpectedRevision
}

func (s *SaveAppProductAtomicRequest) GetExternalSyncKey() *string {
	return s.ExternalSyncKey
}

func (s *SaveAppProductAtomicRequest) GetProduct() map[string]interface{} {
	return s.Product
}

func (s *SaveAppProductAtomicRequest) GetProductId() *string {
	return s.ProductId
}

func (s *SaveAppProductAtomicRequest) GetSkus() []map[string]interface{} {
	return s.Skus
}

func (s *SaveAppProductAtomicRequest) GetSyncMode() *string {
	return s.SyncMode
}

func (s *SaveAppProductAtomicRequest) SetBizId(v string) *SaveAppProductAtomicRequest {
	s.BizId = &v
	return s
}

func (s *SaveAppProductAtomicRequest) SetCategoryIds(v []*string) *SaveAppProductAtomicRequest {
	s.CategoryIds = v
	return s
}

func (s *SaveAppProductAtomicRequest) SetClientToken(v string) *SaveAppProductAtomicRequest {
	s.ClientToken = &v
	return s
}

func (s *SaveAppProductAtomicRequest) SetExpectedRevision(v int64) *SaveAppProductAtomicRequest {
	s.ExpectedRevision = &v
	return s
}

func (s *SaveAppProductAtomicRequest) SetExternalSyncKey(v string) *SaveAppProductAtomicRequest {
	s.ExternalSyncKey = &v
	return s
}

func (s *SaveAppProductAtomicRequest) SetProduct(v map[string]interface{}) *SaveAppProductAtomicRequest {
	s.Product = v
	return s
}

func (s *SaveAppProductAtomicRequest) SetProductId(v string) *SaveAppProductAtomicRequest {
	s.ProductId = &v
	return s
}

func (s *SaveAppProductAtomicRequest) SetSkus(v []map[string]interface{}) *SaveAppProductAtomicRequest {
	s.Skus = v
	return s
}

func (s *SaveAppProductAtomicRequest) SetSyncMode(v string) *SaveAppProductAtomicRequest {
	s.SyncMode = &v
	return s
}

func (s *SaveAppProductAtomicRequest) Validate() error {
	return dara.Validate(s)
}
