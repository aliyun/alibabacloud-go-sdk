// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFindCodeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetActivityCode(v string) *FindCodeResponseBody
	GetActivityCode() *string
	SetCode(v string) *FindCodeResponseBody
	GetCode() *string
	SetEffectiveTime(v string) *FindCodeResponseBody
	GetEffectiveTime() *string
	SetExpireTime(v string) *FindCodeResponseBody
	GetExpireTime() *string
	SetId(v int32) *FindCodeResponseBody
	GetId() *int32
	SetMsg(v string) *FindCodeResponseBody
	GetMsg() *string
	SetNiche(v int32) *FindCodeResponseBody
	GetNiche() *int32
	SetOwnerHid(v int64) *FindCodeResponseBody
	GetOwnerHid() *int64
	SetOwnerId(v int64) *FindCodeResponseBody
	GetOwnerId() *int64
	SetPromotionCode(v string) *FindCodeResponseBody
	GetPromotionCode() *string
	SetRestrictAllUser(v int32) *FindCodeResponseBody
	GetRestrictAllUser() *int32
	SetRestrictSingleUser(v int32) *FindCodeResponseBody
	GetRestrictSingleUser() *int32
	SetSuitableCrow(v int32) *FindCodeResponseBody
	GetSuitableCrow() *int32
}

type FindCodeResponseBody struct {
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

func (s FindCodeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s FindCodeResponseBody) GoString() string {
	return s.String()
}

func (s *FindCodeResponseBody) GetActivityCode() *string {
	return s.ActivityCode
}

func (s *FindCodeResponseBody) GetCode() *string {
	return s.Code
}

func (s *FindCodeResponseBody) GetEffectiveTime() *string {
	return s.EffectiveTime
}

func (s *FindCodeResponseBody) GetExpireTime() *string {
	return s.ExpireTime
}

func (s *FindCodeResponseBody) GetId() *int32 {
	return s.Id
}

func (s *FindCodeResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *FindCodeResponseBody) GetNiche() *int32 {
	return s.Niche
}

func (s *FindCodeResponseBody) GetOwnerHid() *int64 {
	return s.OwnerHid
}

func (s *FindCodeResponseBody) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *FindCodeResponseBody) GetPromotionCode() *string {
	return s.PromotionCode
}

func (s *FindCodeResponseBody) GetRestrictAllUser() *int32 {
	return s.RestrictAllUser
}

func (s *FindCodeResponseBody) GetRestrictSingleUser() *int32 {
	return s.RestrictSingleUser
}

func (s *FindCodeResponseBody) GetSuitableCrow() *int32 {
	return s.SuitableCrow
}

func (s *FindCodeResponseBody) SetActivityCode(v string) *FindCodeResponseBody {
	s.ActivityCode = &v
	return s
}

func (s *FindCodeResponseBody) SetCode(v string) *FindCodeResponseBody {
	s.Code = &v
	return s
}

func (s *FindCodeResponseBody) SetEffectiveTime(v string) *FindCodeResponseBody {
	s.EffectiveTime = &v
	return s
}

func (s *FindCodeResponseBody) SetExpireTime(v string) *FindCodeResponseBody {
	s.ExpireTime = &v
	return s
}

func (s *FindCodeResponseBody) SetId(v int32) *FindCodeResponseBody {
	s.Id = &v
	return s
}

func (s *FindCodeResponseBody) SetMsg(v string) *FindCodeResponseBody {
	s.Msg = &v
	return s
}

func (s *FindCodeResponseBody) SetNiche(v int32) *FindCodeResponseBody {
	s.Niche = &v
	return s
}

func (s *FindCodeResponseBody) SetOwnerHid(v int64) *FindCodeResponseBody {
	s.OwnerHid = &v
	return s
}

func (s *FindCodeResponseBody) SetOwnerId(v int64) *FindCodeResponseBody {
	s.OwnerId = &v
	return s
}

func (s *FindCodeResponseBody) SetPromotionCode(v string) *FindCodeResponseBody {
	s.PromotionCode = &v
	return s
}

func (s *FindCodeResponseBody) SetRestrictAllUser(v int32) *FindCodeResponseBody {
	s.RestrictAllUser = &v
	return s
}

func (s *FindCodeResponseBody) SetRestrictSingleUser(v int32) *FindCodeResponseBody {
	s.RestrictSingleUser = &v
	return s
}

func (s *FindCodeResponseBody) SetSuitableCrow(v int32) *FindCodeResponseBody {
	s.SuitableCrow = &v
	return s
}

func (s *FindCodeResponseBody) Validate() error {
	return dara.Validate(s)
}
