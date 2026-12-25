// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMerchandisePlacementDetectionProResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *MerchandisePlacementDetectionProResponseBody
	GetCode() *string
	SetData(v *MerchandisePlacementDetectionProResponseBodyData) *MerchandisePlacementDetectionProResponseBody
	GetData() *MerchandisePlacementDetectionProResponseBodyData
	SetMessage(v string) *MerchandisePlacementDetectionProResponseBody
	GetMessage() *string
	SetRequestId(v string) *MerchandisePlacementDetectionProResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *MerchandisePlacementDetectionProResponseBody
	GetSuccess() *bool
}

type MerchandisePlacementDetectionProResponseBody struct {
	// The error code.
	//
	// example:
	//
	// success
	Code *string `json:"Code,omitempty" xml:"Code,omitempty"`
	// The detection results of the Pro edition.
	Data *MerchandisePlacementDetectionProResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The return message or failure description.
	//
	// example:
	//
	// Success
	Message *string `json:"Message,omitempty" xml:"Message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 70CBEFDF-BB17-1EB3-8A21-569F3124738F
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the call is successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s MerchandisePlacementDetectionProResponseBody) String() string {
	return dara.Prettify(s)
}

func (s MerchandisePlacementDetectionProResponseBody) GoString() string {
	return s.String()
}

func (s *MerchandisePlacementDetectionProResponseBody) GetCode() *string {
	return s.Code
}

func (s *MerchandisePlacementDetectionProResponseBody) GetData() *MerchandisePlacementDetectionProResponseBodyData {
	return s.Data
}

func (s *MerchandisePlacementDetectionProResponseBody) GetMessage() *string {
	return s.Message
}

func (s *MerchandisePlacementDetectionProResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *MerchandisePlacementDetectionProResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *MerchandisePlacementDetectionProResponseBody) SetCode(v string) *MerchandisePlacementDetectionProResponseBody {
	s.Code = &v
	return s
}

func (s *MerchandisePlacementDetectionProResponseBody) SetData(v *MerchandisePlacementDetectionProResponseBodyData) *MerchandisePlacementDetectionProResponseBody {
	s.Data = v
	return s
}

func (s *MerchandisePlacementDetectionProResponseBody) SetMessage(v string) *MerchandisePlacementDetectionProResponseBody {
	s.Message = &v
	return s
}

func (s *MerchandisePlacementDetectionProResponseBody) SetRequestId(v string) *MerchandisePlacementDetectionProResponseBody {
	s.RequestId = &v
	return s
}

func (s *MerchandisePlacementDetectionProResponseBody) SetSuccess(v bool) *MerchandisePlacementDetectionProResponseBody {
	s.Success = &v
	return s
}

func (s *MerchandisePlacementDetectionProResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type MerchandisePlacementDetectionProResponseBodyData struct {
	// The number of valid bounding boxes.
	//
	// example:
	//
	// 3
	BoxCount *int32 `json:"BoxCount,omitempty" xml:"BoxCount,omitempty"`
	// The list of detection details for each bounding box.
	Data []*MerchandisePlacementDetectionProResponseBodyDataData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The usage information.
	//
	// example:
	//
	// {"ProcessingCount":1}
	UsageMap map[string]*int64 `json:"UsageMap,omitempty" xml:"UsageMap,omitempty"`
}

func (s MerchandisePlacementDetectionProResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s MerchandisePlacementDetectionProResponseBodyData) GoString() string {
	return s.String()
}

func (s *MerchandisePlacementDetectionProResponseBodyData) GetBoxCount() *int32 {
	return s.BoxCount
}

func (s *MerchandisePlacementDetectionProResponseBodyData) GetData() []*MerchandisePlacementDetectionProResponseBodyDataData {
	return s.Data
}

func (s *MerchandisePlacementDetectionProResponseBodyData) GetUsageMap() map[string]*int64 {
	return s.UsageMap
}

func (s *MerchandisePlacementDetectionProResponseBodyData) SetBoxCount(v int32) *MerchandisePlacementDetectionProResponseBodyData {
	s.BoxCount = &v
	return s
}

func (s *MerchandisePlacementDetectionProResponseBodyData) SetData(v []*MerchandisePlacementDetectionProResponseBodyDataData) *MerchandisePlacementDetectionProResponseBodyData {
	s.Data = v
	return s
}

func (s *MerchandisePlacementDetectionProResponseBodyData) SetUsageMap(v map[string]*int64) *MerchandisePlacementDetectionProResponseBodyData {
	s.UsageMap = v
	return s
}

func (s *MerchandisePlacementDetectionProResponseBodyData) Validate() error {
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

type MerchandisePlacementDetectionProResponseBodyDataData struct {
	Bbox []*float64 `json:"Bbox,omitempty" xml:"Bbox,omitempty" type:"Repeated"`
	// The index of the bounding box, starting from 1.
	//
	// example:
	//
	// 1
	Idx *int32 `json:"Idx,omitempty" xml:"Idx,omitempty"`
	// if can be null:
	// true
	Top1 *MerchandisePlacementDetectionProResponseBodyDataDataTop1   `json:"Top1,omitempty" xml:"Top1,omitempty" type:"Struct"`
	Topk []*MerchandisePlacementDetectionProResponseBodyDataDataTopk `json:"Topk,omitempty" xml:"Topk,omitempty" type:"Repeated"`
}

func (s MerchandisePlacementDetectionProResponseBodyDataData) String() string {
	return dara.Prettify(s)
}

func (s MerchandisePlacementDetectionProResponseBodyDataData) GoString() string {
	return s.String()
}

func (s *MerchandisePlacementDetectionProResponseBodyDataData) GetBbox() []*float64 {
	return s.Bbox
}

func (s *MerchandisePlacementDetectionProResponseBodyDataData) GetIdx() *int32 {
	return s.Idx
}

func (s *MerchandisePlacementDetectionProResponseBodyDataData) GetTop1() *MerchandisePlacementDetectionProResponseBodyDataDataTop1 {
	return s.Top1
}

func (s *MerchandisePlacementDetectionProResponseBodyDataData) GetTopk() []*MerchandisePlacementDetectionProResponseBodyDataDataTopk {
	return s.Topk
}

func (s *MerchandisePlacementDetectionProResponseBodyDataData) SetBbox(v []*float64) *MerchandisePlacementDetectionProResponseBodyDataData {
	s.Bbox = v
	return s
}

func (s *MerchandisePlacementDetectionProResponseBodyDataData) SetIdx(v int32) *MerchandisePlacementDetectionProResponseBodyDataData {
	s.Idx = &v
	return s
}

func (s *MerchandisePlacementDetectionProResponseBodyDataData) SetTop1(v *MerchandisePlacementDetectionProResponseBodyDataDataTop1) *MerchandisePlacementDetectionProResponseBodyDataData {
	s.Top1 = v
	return s
}

func (s *MerchandisePlacementDetectionProResponseBodyDataData) SetTopk(v []*MerchandisePlacementDetectionProResponseBodyDataDataTopk) *MerchandisePlacementDetectionProResponseBodyDataData {
	s.Topk = v
	return s
}

func (s *MerchandisePlacementDetectionProResponseBodyDataData) Validate() error {
	if s.Top1 != nil {
		if err := s.Top1.Validate(); err != nil {
			return err
		}
	}
	if s.Topk != nil {
		for _, item := range s.Topk {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type MerchandisePlacementDetectionProResponseBodyDataDataTop1 struct {
	// example:
	//
	// 0.89
	Score *float64 `json:"Score,omitempty" xml:"Score,omitempty"`
	// example:
	//
	// 176079
	SkuId *string `json:"SkuId,omitempty" xml:"SkuId,omitempty"`
	// example:
	//
	// 光明牛奶500ml
	SkuName *string `json:"SkuName,omitempty" xml:"SkuName,omitempty"`
}

func (s MerchandisePlacementDetectionProResponseBodyDataDataTop1) String() string {
	return dara.Prettify(s)
}

func (s MerchandisePlacementDetectionProResponseBodyDataDataTop1) GoString() string {
	return s.String()
}

func (s *MerchandisePlacementDetectionProResponseBodyDataDataTop1) GetScore() *float64 {
	return s.Score
}

func (s *MerchandisePlacementDetectionProResponseBodyDataDataTop1) GetSkuId() *string {
	return s.SkuId
}

func (s *MerchandisePlacementDetectionProResponseBodyDataDataTop1) GetSkuName() *string {
	return s.SkuName
}

func (s *MerchandisePlacementDetectionProResponseBodyDataDataTop1) SetScore(v float64) *MerchandisePlacementDetectionProResponseBodyDataDataTop1 {
	s.Score = &v
	return s
}

func (s *MerchandisePlacementDetectionProResponseBodyDataDataTop1) SetSkuId(v string) *MerchandisePlacementDetectionProResponseBodyDataDataTop1 {
	s.SkuId = &v
	return s
}

func (s *MerchandisePlacementDetectionProResponseBodyDataDataTop1) SetSkuName(v string) *MerchandisePlacementDetectionProResponseBodyDataDataTop1 {
	s.SkuName = &v
	return s
}

func (s *MerchandisePlacementDetectionProResponseBodyDataDataTop1) Validate() error {
	return dara.Validate(s)
}

type MerchandisePlacementDetectionProResponseBodyDataDataTopk struct {
	// example:
	//
	// 2
	Rank *int32 `json:"Rank,omitempty" xml:"Rank,omitempty"`
	// example:
	//
	// 0.82
	Score *float64 `json:"Score,omitempty" xml:"Score,omitempty"`
	// example:
	//
	// 50032804
	SkuId *string `json:"SkuId,omitempty" xml:"SkuId,omitempty"`
	// example:
	//
	// 王饺子
	SkuName *string `json:"SkuName,omitempty" xml:"SkuName,omitempty"`
}

func (s MerchandisePlacementDetectionProResponseBodyDataDataTopk) String() string {
	return dara.Prettify(s)
}

func (s MerchandisePlacementDetectionProResponseBodyDataDataTopk) GoString() string {
	return s.String()
}

func (s *MerchandisePlacementDetectionProResponseBodyDataDataTopk) GetRank() *int32 {
	return s.Rank
}

func (s *MerchandisePlacementDetectionProResponseBodyDataDataTopk) GetScore() *float64 {
	return s.Score
}

func (s *MerchandisePlacementDetectionProResponseBodyDataDataTopk) GetSkuId() *string {
	return s.SkuId
}

func (s *MerchandisePlacementDetectionProResponseBodyDataDataTopk) GetSkuName() *string {
	return s.SkuName
}

func (s *MerchandisePlacementDetectionProResponseBodyDataDataTopk) SetRank(v int32) *MerchandisePlacementDetectionProResponseBodyDataDataTopk {
	s.Rank = &v
	return s
}

func (s *MerchandisePlacementDetectionProResponseBodyDataDataTopk) SetScore(v float64) *MerchandisePlacementDetectionProResponseBodyDataDataTopk {
	s.Score = &v
	return s
}

func (s *MerchandisePlacementDetectionProResponseBodyDataDataTopk) SetSkuId(v string) *MerchandisePlacementDetectionProResponseBodyDataDataTopk {
	s.SkuId = &v
	return s
}

func (s *MerchandisePlacementDetectionProResponseBodyDataDataTopk) SetSkuName(v string) *MerchandisePlacementDetectionProResponseBodyDataDataTopk {
	s.SkuName = &v
	return s
}

func (s *MerchandisePlacementDetectionProResponseBodyDataDataTopk) Validate() error {
	return dara.Validate(s)
}
