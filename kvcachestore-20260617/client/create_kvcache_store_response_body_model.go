// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateKVCacheStoreResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetKvcsId(v string) *CreateKVCacheStoreResponseBody
	GetKvcsId() *string
	SetOrderId(v string) *CreateKVCacheStoreResponseBody
	GetOrderId() *string
	SetRequestId(v string) *CreateKVCacheStoreResponseBody
	GetRequestId() *string
}

type CreateKVCacheStoreResponseBody struct {
	// The ID of the newly created KVCacheStore.
	//
	// example:
	//
	// kvs-xxxxx
	KvcsId *string `json:"KvcsId,omitempty" xml:"KvcsId,omitempty"`
	// The ID of the order generated for this creation request.
	//
	// example:
	//
	// order-xxxxx
	OrderId *string `json:"OrderId,omitempty" xml:"OrderId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// API-a6e81d15-1b36-4d37-ad61-593531e7fa58
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s CreateKVCacheStoreResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateKVCacheStoreResponseBody) GoString() string {
	return s.String()
}

func (s *CreateKVCacheStoreResponseBody) GetKvcsId() *string {
	return s.KvcsId
}

func (s *CreateKVCacheStoreResponseBody) GetOrderId() *string {
	return s.OrderId
}

func (s *CreateKVCacheStoreResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateKVCacheStoreResponseBody) SetKvcsId(v string) *CreateKVCacheStoreResponseBody {
	s.KvcsId = &v
	return s
}

func (s *CreateKVCacheStoreResponseBody) SetOrderId(v string) *CreateKVCacheStoreResponseBody {
	s.OrderId = &v
	return s
}

func (s *CreateKVCacheStoreResponseBody) SetRequestId(v string) *CreateKVCacheStoreResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateKVCacheStoreResponseBody) Validate() error {
	return dara.Validate(s)
}
