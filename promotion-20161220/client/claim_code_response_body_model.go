// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iClaimCodeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetActivityCode(v string) *ClaimCodeResponseBody
	GetActivityCode() *string
	SetCode(v string) *ClaimCodeResponseBody
	GetCode() *string
	SetEffectiveTime(v string) *ClaimCodeResponseBody
	GetEffectiveTime() *string
	SetExpireTime(v string) *ClaimCodeResponseBody
	GetExpireTime() *string
	SetId(v int32) *ClaimCodeResponseBody
	GetId() *int32
	SetMsg(v string) *ClaimCodeResponseBody
	GetMsg() *string
	SetNiche(v int32) *ClaimCodeResponseBody
	GetNiche() *int32
	SetOwnerHid(v int64) *ClaimCodeResponseBody
	GetOwnerHid() *int64
	SetOwnerId(v int64) *ClaimCodeResponseBody
	GetOwnerId() *int64
	SetPromotionCode(v string) *ClaimCodeResponseBody
	GetPromotionCode() *string
	SetRestrictAllUser(v int32) *ClaimCodeResponseBody
	GetRestrictAllUser() *int32
	SetRestrictSingleUser(v int32) *ClaimCodeResponseBody
	GetRestrictSingleUser() *int32
	SetSuitableCrow(v int32) *ClaimCodeResponseBody
	GetSuitableCrow() *int32
}

type ClaimCodeResponseBody struct {
	ActivityCode       *string `json:"activityCode,omitempty" xml:"activityCode,omitempty"`
	Code               *string `json:"code,omitempty" xml:"code,omitempty"`
	EffectiveTime      *string `json:"effectiveTime,omitempty" xml:"effectiveTime,omitempty"`
	ExpireTime         *string `json:"expireTime,omitempty" xml:"expireTime,omitempty"`
	Id                 *int32  `json:"id,omitempty" xml:"id,omitempty"`
	Msg                *string `json:"msg,omitempty" xml:"msg,omitempty"`
	Niche              *int32  `json:"niche,omitempty" xml:"niche,omitempty"`
	OwnerHid           *int64  `json:"ownerHid,omitempty" xml:"ownerHid,omitempty"`
	OwnerId            *int64  `json:"ownerId,omitempty" xml:"ownerId,omitempty"`
	PromotionCode      *string `json:"promotionCode,omitempty" xml:"promotionCode,omitempty"`
	RestrictAllUser    *int32  `json:"restrictAllUser,omitempty" xml:"restrictAllUser,omitempty"`
	RestrictSingleUser *int32  `json:"restrictSingleUser,omitempty" xml:"restrictSingleUser,omitempty"`
	SuitableCrow       *int32  `json:"suitableCrow,omitempty" xml:"suitableCrow,omitempty"`
}

func (s ClaimCodeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ClaimCodeResponseBody) GoString() string {
	return s.String()
}

func (s *ClaimCodeResponseBody) GetActivityCode() *string {
	return s.ActivityCode
}

func (s *ClaimCodeResponseBody) GetCode() *string {
	return s.Code
}

func (s *ClaimCodeResponseBody) GetEffectiveTime() *string {
	return s.EffectiveTime
}

func (s *ClaimCodeResponseBody) GetExpireTime() *string {
	return s.ExpireTime
}

func (s *ClaimCodeResponseBody) GetId() *int32 {
	return s.Id
}

func (s *ClaimCodeResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *ClaimCodeResponseBody) GetNiche() *int32 {
	return s.Niche
}

func (s *ClaimCodeResponseBody) GetOwnerHid() *int64 {
	return s.OwnerHid
}

func (s *ClaimCodeResponseBody) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *ClaimCodeResponseBody) GetPromotionCode() *string {
	return s.PromotionCode
}

func (s *ClaimCodeResponseBody) GetRestrictAllUser() *int32 {
	return s.RestrictAllUser
}

func (s *ClaimCodeResponseBody) GetRestrictSingleUser() *int32 {
	return s.RestrictSingleUser
}

func (s *ClaimCodeResponseBody) GetSuitableCrow() *int32 {
	return s.SuitableCrow
}

func (s *ClaimCodeResponseBody) SetActivityCode(v string) *ClaimCodeResponseBody {
	s.ActivityCode = &v
	return s
}

func (s *ClaimCodeResponseBody) SetCode(v string) *ClaimCodeResponseBody {
	s.Code = &v
	return s
}

func (s *ClaimCodeResponseBody) SetEffectiveTime(v string) *ClaimCodeResponseBody {
	s.EffectiveTime = &v
	return s
}

func (s *ClaimCodeResponseBody) SetExpireTime(v string) *ClaimCodeResponseBody {
	s.ExpireTime = &v
	return s
}

func (s *ClaimCodeResponseBody) SetId(v int32) *ClaimCodeResponseBody {
	s.Id = &v
	return s
}

func (s *ClaimCodeResponseBody) SetMsg(v string) *ClaimCodeResponseBody {
	s.Msg = &v
	return s
}

func (s *ClaimCodeResponseBody) SetNiche(v int32) *ClaimCodeResponseBody {
	s.Niche = &v
	return s
}

func (s *ClaimCodeResponseBody) SetOwnerHid(v int64) *ClaimCodeResponseBody {
	s.OwnerHid = &v
	return s
}

func (s *ClaimCodeResponseBody) SetOwnerId(v int64) *ClaimCodeResponseBody {
	s.OwnerId = &v
	return s
}

func (s *ClaimCodeResponseBody) SetPromotionCode(v string) *ClaimCodeResponseBody {
	s.PromotionCode = &v
	return s
}

func (s *ClaimCodeResponseBody) SetRestrictAllUser(v int32) *ClaimCodeResponseBody {
	s.RestrictAllUser = &v
	return s
}

func (s *ClaimCodeResponseBody) SetRestrictSingleUser(v int32) *ClaimCodeResponseBody {
	s.RestrictSingleUser = &v
	return s
}

func (s *ClaimCodeResponseBody) SetSuitableCrow(v int32) *ClaimCodeResponseBody {
	s.SuitableCrow = &v
	return s
}

func (s *ClaimCodeResponseBody) Validate() error {
	return dara.Validate(s)
}
