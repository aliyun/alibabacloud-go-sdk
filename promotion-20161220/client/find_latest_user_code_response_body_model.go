// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFindLatestUserCodeResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *FindLatestUserCodeResponseBody
	GetCode() *string
	SetData(v *FindLatestUserCodeResponseBodyData) *FindLatestUserCodeResponseBody
	GetData() *FindLatestUserCodeResponseBodyData
	SetMsg(v string) *FindLatestUserCodeResponseBody
	GetMsg() *string
}

type FindLatestUserCodeResponseBody struct {
	Code *string                             `json:"code,omitempty" xml:"code,omitempty"`
	Data *FindLatestUserCodeResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	Msg  *string                             `json:"msg,omitempty" xml:"msg,omitempty"`
}

func (s FindLatestUserCodeResponseBody) String() string {
	return dara.Prettify(s)
}

func (s FindLatestUserCodeResponseBody) GoString() string {
	return s.String()
}

func (s *FindLatestUserCodeResponseBody) GetCode() *string {
	return s.Code
}

func (s *FindLatestUserCodeResponseBody) GetData() *FindLatestUserCodeResponseBodyData {
	return s.Data
}

func (s *FindLatestUserCodeResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *FindLatestUserCodeResponseBody) SetCode(v string) *FindLatestUserCodeResponseBody {
	s.Code = &v
	return s
}

func (s *FindLatestUserCodeResponseBody) SetData(v *FindLatestUserCodeResponseBodyData) *FindLatestUserCodeResponseBody {
	s.Data = v
	return s
}

func (s *FindLatestUserCodeResponseBody) SetMsg(v string) *FindLatestUserCodeResponseBody {
	s.Msg = &v
	return s
}

func (s *FindLatestUserCodeResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type FindLatestUserCodeResponseBodyData struct {
	PromotionCode []*FindLatestUserCodeResponseBodyDataPromotionCode `json:"PromotionCode,omitempty" xml:"PromotionCode,omitempty" type:"Repeated"`
}

func (s FindLatestUserCodeResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s FindLatestUserCodeResponseBodyData) GoString() string {
	return s.String()
}

func (s *FindLatestUserCodeResponseBodyData) GetPromotionCode() []*FindLatestUserCodeResponseBodyDataPromotionCode {
	return s.PromotionCode
}

func (s *FindLatestUserCodeResponseBodyData) SetPromotionCode(v []*FindLatestUserCodeResponseBodyDataPromotionCode) *FindLatestUserCodeResponseBodyData {
	s.PromotionCode = v
	return s
}

func (s *FindLatestUserCodeResponseBodyData) Validate() error {
	if s.PromotionCode != nil {
		for _, item := range s.PromotionCode {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type FindLatestUserCodeResponseBodyDataPromotionCode struct {
	ActivityCode       *string `json:"activityCode,omitempty" xml:"activityCode,omitempty"`
	EffectiveTime      *string `json:"effectiveTime,omitempty" xml:"effectiveTime,omitempty"`
	ExpireTime         *string `json:"expireTime,omitempty" xml:"expireTime,omitempty"`
	Id                 *int32  `json:"id,omitempty" xml:"id,omitempty"`
	Niche              *int32  `json:"niche,omitempty" xml:"niche,omitempty"`
	OwnerHid           *int64  `json:"ownerHid,omitempty" xml:"ownerHid,omitempty"`
	OwnerId            *int64  `json:"ownerId,omitempty" xml:"ownerId,omitempty"`
	PromotionCode      *string `json:"promotionCode,omitempty" xml:"promotionCode,omitempty"`
	RestrictAllUser    *int32  `json:"restrictAllUser,omitempty" xml:"restrictAllUser,omitempty"`
	RestrictSingleUser *int32  `json:"restrictSingleUser,omitempty" xml:"restrictSingleUser,omitempty"`
	SuitableCrow       *int32  `json:"suitableCrow,omitempty" xml:"suitableCrow,omitempty"`
}

func (s FindLatestUserCodeResponseBodyDataPromotionCode) String() string {
	return dara.Prettify(s)
}

func (s FindLatestUserCodeResponseBodyDataPromotionCode) GoString() string {
	return s.String()
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) GetActivityCode() *string {
	return s.ActivityCode
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) GetEffectiveTime() *string {
	return s.EffectiveTime
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) GetExpireTime() *string {
	return s.ExpireTime
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) GetId() *int32 {
	return s.Id
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) GetNiche() *int32 {
	return s.Niche
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) GetOwnerHid() *int64 {
	return s.OwnerHid
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) GetOwnerId() *int64 {
	return s.OwnerId
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) GetPromotionCode() *string {
	return s.PromotionCode
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) GetRestrictAllUser() *int32 {
	return s.RestrictAllUser
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) GetRestrictSingleUser() *int32 {
	return s.RestrictSingleUser
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) GetSuitableCrow() *int32 {
	return s.SuitableCrow
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) SetActivityCode(v string) *FindLatestUserCodeResponseBodyDataPromotionCode {
	s.ActivityCode = &v
	return s
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) SetEffectiveTime(v string) *FindLatestUserCodeResponseBodyDataPromotionCode {
	s.EffectiveTime = &v
	return s
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) SetExpireTime(v string) *FindLatestUserCodeResponseBodyDataPromotionCode {
	s.ExpireTime = &v
	return s
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) SetId(v int32) *FindLatestUserCodeResponseBodyDataPromotionCode {
	s.Id = &v
	return s
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) SetNiche(v int32) *FindLatestUserCodeResponseBodyDataPromotionCode {
	s.Niche = &v
	return s
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) SetOwnerHid(v int64) *FindLatestUserCodeResponseBodyDataPromotionCode {
	s.OwnerHid = &v
	return s
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) SetOwnerId(v int64) *FindLatestUserCodeResponseBodyDataPromotionCode {
	s.OwnerId = &v
	return s
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) SetPromotionCode(v string) *FindLatestUserCodeResponseBodyDataPromotionCode {
	s.PromotionCode = &v
	return s
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) SetRestrictAllUser(v int32) *FindLatestUserCodeResponseBodyDataPromotionCode {
	s.RestrictAllUser = &v
	return s
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) SetRestrictSingleUser(v int32) *FindLatestUserCodeResponseBodyDataPromotionCode {
	s.RestrictSingleUser = &v
	return s
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) SetSuitableCrow(v int32) *FindLatestUserCodeResponseBodyDataPromotionCode {
	s.SuitableCrow = &v
	return s
}

func (s *FindLatestUserCodeResponseBodyDataPromotionCode) Validate() error {
	return dara.Validate(s)
}
