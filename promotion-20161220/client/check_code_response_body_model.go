// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckCodeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetActivityCode(v string) *CheckCodeResponseBody
	GetActivityCode() *string
	SetCode(v string) *CheckCodeResponseBody
	GetCode() *string
	SetEffectiveTime(v string) *CheckCodeResponseBody
	GetEffectiveTime() *string
	SetExpireTime(v string) *CheckCodeResponseBody
	GetExpireTime() *string
	SetId(v int32) *CheckCodeResponseBody
	GetId() *int32
	SetMsg(v string) *CheckCodeResponseBody
	GetMsg() *string
	SetNiche(v int32) *CheckCodeResponseBody
	GetNiche() *int32
	SetOwnerHid(v int64) *CheckCodeResponseBody
	GetOwnerHid() *int64
	SetOwnerId(v int64) *CheckCodeResponseBody
	GetOwnerId() *int64
	SetPromotionCode(v string) *CheckCodeResponseBody
	GetPromotionCode() *string
	SetRestrictAllUser(v int32) *CheckCodeResponseBody
	GetRestrictAllUser() *int32
	SetRestrictSingleUser(v int32) *CheckCodeResponseBody
	GetRestrictSingleUser() *int32
	SetSuitableCrow(v int32) *CheckCodeResponseBody
	GetSuitableCrow() *int32
}

type CheckCodeResponseBody struct {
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

func (s CheckCodeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CheckCodeResponseBody) GoString() string {
	return s.String()
}

func (s *CheckCodeResponseBody) GetActivityCode() *string {
	return s.ActivityCode
}

func (s *CheckCodeResponseBody) GetCode() *string {
	return s.Code
}

func (s *CheckCodeResponseBody) GetEffectiveTime() *string {
	return s.EffectiveTime
}

func (s *CheckCodeResponseBody) GetExpireTime() *string {
	return s.ExpireTime
}

func (s *CheckCodeResponseBody) GetId() *int32 {
	return s.Id
}

func (s *CheckCodeResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *CheckCodeResponseBody) GetNiche() *int32 {
	return s.Niche
}

func (s *CheckCodeResponseBody) GetOwnerHid() *int64 {
	return s.OwnerHid
}

func (s *CheckCodeResponseBody) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *CheckCodeResponseBody) GetPromotionCode() *string {
	return s.PromotionCode
}

func (s *CheckCodeResponseBody) GetRestrictAllUser() *int32 {
	return s.RestrictAllUser
}

func (s *CheckCodeResponseBody) GetRestrictSingleUser() *int32 {
	return s.RestrictSingleUser
}

func (s *CheckCodeResponseBody) GetSuitableCrow() *int32 {
	return s.SuitableCrow
}

func (s *CheckCodeResponseBody) SetActivityCode(v string) *CheckCodeResponseBody {
	s.ActivityCode = &v
	return s
}

func (s *CheckCodeResponseBody) SetCode(v string) *CheckCodeResponseBody {
	s.Code = &v
	return s
}

func (s *CheckCodeResponseBody) SetEffectiveTime(v string) *CheckCodeResponseBody {
	s.EffectiveTime = &v
	return s
}

func (s *CheckCodeResponseBody) SetExpireTime(v string) *CheckCodeResponseBody {
	s.ExpireTime = &v
	return s
}

func (s *CheckCodeResponseBody) SetId(v int32) *CheckCodeResponseBody {
	s.Id = &v
	return s
}

func (s *CheckCodeResponseBody) SetMsg(v string) *CheckCodeResponseBody {
	s.Msg = &v
	return s
}

func (s *CheckCodeResponseBody) SetNiche(v int32) *CheckCodeResponseBody {
	s.Niche = &v
	return s
}

func (s *CheckCodeResponseBody) SetOwnerHid(v int64) *CheckCodeResponseBody {
	s.OwnerHid = &v
	return s
}

func (s *CheckCodeResponseBody) SetOwnerId(v int64) *CheckCodeResponseBody {
	s.OwnerId = &v
	return s
}

func (s *CheckCodeResponseBody) SetPromotionCode(v string) *CheckCodeResponseBody {
	s.PromotionCode = &v
	return s
}

func (s *CheckCodeResponseBody) SetRestrictAllUser(v int32) *CheckCodeResponseBody {
	s.RestrictAllUser = &v
	return s
}

func (s *CheckCodeResponseBody) SetRestrictSingleUser(v int32) *CheckCodeResponseBody {
	s.RestrictSingleUser = &v
	return s
}

func (s *CheckCodeResponseBody) SetSuitableCrow(v int32) *CheckCodeResponseBody {
	s.SuitableCrow = &v
	return s
}

func (s *CheckCodeResponseBody) Validate() error {
	return dara.Validate(s)
}
