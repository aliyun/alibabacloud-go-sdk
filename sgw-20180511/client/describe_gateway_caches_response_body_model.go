// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeGatewayCachesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCaches(v *DescribeGatewayCachesResponseBodyCaches) *DescribeGatewayCachesResponseBody
	GetCaches() *DescribeGatewayCachesResponseBodyCaches
	SetCode(v string) *DescribeGatewayCachesResponseBody
	GetCode() *string
	SetMessage(v string) *DescribeGatewayCachesResponseBody
	GetMessage() *string
	SetRequestId(v string) *DescribeGatewayCachesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DescribeGatewayCachesResponseBody
	GetSuccess() *bool
}

type DescribeGatewayCachesResponseBody struct {
	Caches *DescribeGatewayCachesResponseBodyCaches `json:"Caches,omitempty" xml:"Caches,omitempty" type:"Struct"`
	// The status code. A status code of 200 indicates that the request is successful.
	//
	// example:
	//
	// 200
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The message that is returned.
	//
	// example:
	//
	// successful
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The ID of the request.
	//
	// example:
	//
	// 40797B4D-09D9-482E-B163-CCB568BADE35
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request is successful.
	//
	// example:
	//
	// true
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s DescribeGatewayCachesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayCachesResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeGatewayCachesResponseBody) GetCaches() *DescribeGatewayCachesResponseBodyCaches {
	return s.Caches
}

func (s *DescribeGatewayCachesResponseBody) GetCode() *string {
	return s.Code
}

func (s *DescribeGatewayCachesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *DescribeGatewayCachesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeGatewayCachesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DescribeGatewayCachesResponseBody) SetCaches(v *DescribeGatewayCachesResponseBodyCaches) *DescribeGatewayCachesResponseBody {
	s.Caches = v
	return s
}

func (s *DescribeGatewayCachesResponseBody) SetCode(v string) *DescribeGatewayCachesResponseBody {
	s.Code = &v
	return s
}

func (s *DescribeGatewayCachesResponseBody) SetMessage(v string) *DescribeGatewayCachesResponseBody {
	s.Message = &v
	return s
}

func (s *DescribeGatewayCachesResponseBody) SetRequestId(v string) *DescribeGatewayCachesResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeGatewayCachesResponseBody) SetSuccess(v bool) *DescribeGatewayCachesResponseBody {
	s.Success = &v
	return s
}

func (s *DescribeGatewayCachesResponseBody) Validate() error {
	if s.Caches != nil {
		if err := s.Caches.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeGatewayCachesResponseBodyCaches struct {
	Cache []*DescribeGatewayCachesResponseBodyCachesCache `json:"Cache,omitempty" xml:"Cache,omitempty" type:"Repeated"`
}

func (s DescribeGatewayCachesResponseBodyCaches) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayCachesResponseBodyCaches) GoString() string {
	return s.String()
}

func (s *DescribeGatewayCachesResponseBodyCaches) GetCache() []*DescribeGatewayCachesResponseBodyCachesCache {
	return s.Cache
}

func (s *DescribeGatewayCachesResponseBodyCaches) SetCache(v []*DescribeGatewayCachesResponseBodyCachesCache) *DescribeGatewayCachesResponseBodyCaches {
	s.Cache = v
	return s
}

func (s *DescribeGatewayCachesResponseBodyCaches) Validate() error {
	if s.Cache != nil {
		for _, item := range s.Cache {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeGatewayCachesResponseBodyCachesCache struct {
	BuyURL                 *string `json:"BuyURL,omitempty" xml:"BuyURL,omitempty"`
	CacheId                *string `json:"CacheId,omitempty" xml:"CacheId,omitempty"`
	CacheType              *string `json:"CacheType,omitempty" xml:"CacheType,omitempty"`
	ExpireStatus           *int32  `json:"ExpireStatus,omitempty" xml:"ExpireStatus,omitempty"`
	ExpiredTime            *int64  `json:"ExpiredTime,omitempty" xml:"ExpiredTime,omitempty"`
	Iops                   *int64  `json:"Iops,omitempty" xml:"Iops,omitempty"`
	IsDirectExpand         *string `json:"IsDirectExpand,omitempty" xml:"IsDirectExpand,omitempty"`
	IsNoPartition          *bool   `json:"IsNoPartition,omitempty" xml:"IsNoPartition,omitempty"`
	IsUsed                 *bool   `json:"IsUsed,omitempty" xml:"IsUsed,omitempty"`
	LocalFilePath          *string `json:"LocalFilePath,omitempty" xml:"LocalFilePath,omitempty"`
	PerformanceLevel       *string `json:"PerformanceLevel,omitempty" xml:"PerformanceLevel,omitempty"`
	RenewURL               *string `json:"RenewURL,omitempty" xml:"RenewURL,omitempty"`
	SizeInGB               *int64  `json:"SizeInGB,omitempty" xml:"SizeInGB,omitempty"`
	SubscriptionInstanceId *string `json:"SubscriptionInstanceId,omitempty" xml:"SubscriptionInstanceId,omitempty"`
}

func (s DescribeGatewayCachesResponseBodyCachesCache) String() string {
	return dara.Prettify(s)
}

func (s DescribeGatewayCachesResponseBodyCachesCache) GoString() string {
	return s.String()
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) GetBuyURL() *string {
	return s.BuyURL
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) GetCacheId() *string {
	return s.CacheId
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) GetCacheType() *string {
	return s.CacheType
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) GetExpireStatus() *int32 {
	return s.ExpireStatus
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) GetExpiredTime() *int64 {
	return s.ExpiredTime
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) GetIops() *int64 {
	return s.Iops
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) GetIsDirectExpand() *string {
	return s.IsDirectExpand
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) GetIsNoPartition() *bool {
	return s.IsNoPartition
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) GetIsUsed() *bool {
	return s.IsUsed
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) GetLocalFilePath() *string {
	return s.LocalFilePath
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) GetPerformanceLevel() *string {
	return s.PerformanceLevel
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) GetRenewURL() *string {
	return s.RenewURL
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) GetSizeInGB() *int64 {
	return s.SizeInGB
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) GetSubscriptionInstanceId() *string {
	return s.SubscriptionInstanceId
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) SetBuyURL(v string) *DescribeGatewayCachesResponseBodyCachesCache {
	s.BuyURL = &v
	return s
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) SetCacheId(v string) *DescribeGatewayCachesResponseBodyCachesCache {
	s.CacheId = &v
	return s
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) SetCacheType(v string) *DescribeGatewayCachesResponseBodyCachesCache {
	s.CacheType = &v
	return s
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) SetExpireStatus(v int32) *DescribeGatewayCachesResponseBodyCachesCache {
	s.ExpireStatus = &v
	return s
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) SetExpiredTime(v int64) *DescribeGatewayCachesResponseBodyCachesCache {
	s.ExpiredTime = &v
	return s
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) SetIops(v int64) *DescribeGatewayCachesResponseBodyCachesCache {
	s.Iops = &v
	return s
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) SetIsDirectExpand(v string) *DescribeGatewayCachesResponseBodyCachesCache {
	s.IsDirectExpand = &v
	return s
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) SetIsNoPartition(v bool) *DescribeGatewayCachesResponseBodyCachesCache {
	s.IsNoPartition = &v
	return s
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) SetIsUsed(v bool) *DescribeGatewayCachesResponseBodyCachesCache {
	s.IsUsed = &v
	return s
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) SetLocalFilePath(v string) *DescribeGatewayCachesResponseBodyCachesCache {
	s.LocalFilePath = &v
	return s
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) SetPerformanceLevel(v string) *DescribeGatewayCachesResponseBodyCachesCache {
	s.PerformanceLevel = &v
	return s
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) SetRenewURL(v string) *DescribeGatewayCachesResponseBodyCachesCache {
	s.RenewURL = &v
	return s
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) SetSizeInGB(v int64) *DescribeGatewayCachesResponseBodyCachesCache {
	s.SizeInGB = &v
	return s
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) SetSubscriptionInstanceId(v string) *DescribeGatewayCachesResponseBodyCachesCache {
	s.SubscriptionInstanceId = &v
	return s
}

func (s *DescribeGatewayCachesResponseBodyCachesCache) Validate() error {
	return dara.Validate(s)
}
