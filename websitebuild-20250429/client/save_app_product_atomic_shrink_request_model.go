// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSaveAppProductAtomicShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBizId(v string) *SaveAppProductAtomicShrinkRequest
	GetBizId() *string
	SetCategoryIdsShrink(v string) *SaveAppProductAtomicShrinkRequest
	GetCategoryIdsShrink() *string
	SetClientToken(v string) *SaveAppProductAtomicShrinkRequest
	GetClientToken() *string
	SetExpectedRevision(v int64) *SaveAppProductAtomicShrinkRequest
	GetExpectedRevision() *int64
	SetExternalSyncKey(v string) *SaveAppProductAtomicShrinkRequest
	GetExternalSyncKey() *string
	SetProductShrink(v string) *SaveAppProductAtomicShrinkRequest
	GetProductShrink() *string
	SetProductId(v string) *SaveAppProductAtomicShrinkRequest
	GetProductId() *string
	SetSkusShrink(v string) *SaveAppProductAtomicShrinkRequest
	GetSkusShrink() *string
	SetSyncMode(v string) *SaveAppProductAtomicShrinkRequest
	GetSyncMode() *string
}

type SaveAppProductAtomicShrinkRequest struct {
	// The business ID of the target site. Use a site that the current account has permissions to manage and where the standard CMS is initialized.
	//
	// example:
	//
	// WS20261215090000000001
	BizId *string `json:"BizId,omitempty" xml:"BizId,omitempty"`
	// The list of category UUIDs to associate with the product.
	CategoryIdsShrink *string `json:"CategoryIds,omitempty" xml:"CategoryIds,omitempty"`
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
	ProductShrink *string `json:"Product,omitempty" xml:"Product,omitempty"`
	// The UUID of the product to update. Provide this parameter along with ExpectedRevision when updating a product. Omit both parameters when creating a product.
	//
	// example:
	//
	// c45ac3e8-e885-4b8f-91c9-b5b9a3103c21
	ProductId *string `json:"ProductId,omitempty" xml:"ProductId,omitempty"`
	// The product specification details. Each object describes a SKU and uses fields such as sku_code, spec_key, and price.
	SkusShrink *string `json:"Skus,omitempty" xml:"Skus,omitempty"`
	// The synchronization mode for child items. Use patch_children for partial updates and replace_children for full replacements. Provide all child items when performing a full replacement.
	//
	// example:
	//
	// patch_children
	SyncMode *string `json:"SyncMode,omitempty" xml:"SyncMode,omitempty"`
}

func (s SaveAppProductAtomicShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SaveAppProductAtomicShrinkRequest) GoString() string {
	return s.String()
}

func (s *SaveAppProductAtomicShrinkRequest) GetBizId() *string {
	return s.BizId
}

func (s *SaveAppProductAtomicShrinkRequest) GetCategoryIdsShrink() *string {
	return s.CategoryIdsShrink
}

func (s *SaveAppProductAtomicShrinkRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *SaveAppProductAtomicShrinkRequest) GetExpectedRevision() *int64 {
	return s.ExpectedRevision
}

func (s *SaveAppProductAtomicShrinkRequest) GetExternalSyncKey() *string {
	return s.ExternalSyncKey
}

func (s *SaveAppProductAtomicShrinkRequest) GetProductShrink() *string {
	return s.ProductShrink
}

func (s *SaveAppProductAtomicShrinkRequest) GetProductId() *string {
	return s.ProductId
}

func (s *SaveAppProductAtomicShrinkRequest) GetSkusShrink() *string {
	return s.SkusShrink
}

func (s *SaveAppProductAtomicShrinkRequest) GetSyncMode() *string {
	return s.SyncMode
}

func (s *SaveAppProductAtomicShrinkRequest) SetBizId(v string) *SaveAppProductAtomicShrinkRequest {
	s.BizId = &v
	return s
}

func (s *SaveAppProductAtomicShrinkRequest) SetCategoryIdsShrink(v string) *SaveAppProductAtomicShrinkRequest {
	s.CategoryIdsShrink = &v
	return s
}

func (s *SaveAppProductAtomicShrinkRequest) SetClientToken(v string) *SaveAppProductAtomicShrinkRequest {
	s.ClientToken = &v
	return s
}

func (s *SaveAppProductAtomicShrinkRequest) SetExpectedRevision(v int64) *SaveAppProductAtomicShrinkRequest {
	s.ExpectedRevision = &v
	return s
}

func (s *SaveAppProductAtomicShrinkRequest) SetExternalSyncKey(v string) *SaveAppProductAtomicShrinkRequest {
	s.ExternalSyncKey = &v
	return s
}

func (s *SaveAppProductAtomicShrinkRequest) SetProductShrink(v string) *SaveAppProductAtomicShrinkRequest {
	s.ProductShrink = &v
	return s
}

func (s *SaveAppProductAtomicShrinkRequest) SetProductId(v string) *SaveAppProductAtomicShrinkRequest {
	s.ProductId = &v
	return s
}

func (s *SaveAppProductAtomicShrinkRequest) SetSkusShrink(v string) *SaveAppProductAtomicShrinkRequest {
	s.SkusShrink = &v
	return s
}

func (s *SaveAppProductAtomicShrinkRequest) SetSyncMode(v string) *SaveAppProductAtomicShrinkRequest {
	s.SyncMode = &v
	return s
}

func (s *SaveAppProductAtomicShrinkRequest) Validate() error {
	return dara.Validate(s)
}
