// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSasLeftConditionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetConditionList(v []*DescribeSasLeftConditionResponseBodyConditionList) *DescribeSasLeftConditionResponseBody
	GetConditionList() []*DescribeSasLeftConditionResponseBodyConditionList
	SetRequestId(v string) *DescribeSasLeftConditionResponseBody
	GetRequestId() *string
}

type DescribeSasLeftConditionResponseBody struct {
	ConditionList []*DescribeSasLeftConditionResponseBodyConditionList `json:"ConditionList,omitempty" xml:"ConditionList,omitempty" type:"Repeated"`
	RequestId     *string                                              `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeSasLeftConditionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasLeftConditionResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSasLeftConditionResponseBody) GetConditionList() []*DescribeSasLeftConditionResponseBodyConditionList {
	return s.ConditionList
}

func (s *DescribeSasLeftConditionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSasLeftConditionResponseBody) SetConditionList(v []*DescribeSasLeftConditionResponseBodyConditionList) *DescribeSasLeftConditionResponseBody {
	s.ConditionList = v
	return s
}

func (s *DescribeSasLeftConditionResponseBody) SetRequestId(v string) *DescribeSasLeftConditionResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSasLeftConditionResponseBody) Validate() error {
	if s.ConditionList != nil {
		for _, item := range s.ConditionList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSasLeftConditionResponseBodyConditionList struct {
	Count *int32  `json:"Count,omitempty" xml:"Count,omitempty"`
	Id    *string `json:"Id,omitempty" xml:"Id,omitempty"`
	Name  *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s DescribeSasLeftConditionResponseBodyConditionList) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasLeftConditionResponseBodyConditionList) GoString() string {
	return s.String()
}

func (s *DescribeSasLeftConditionResponseBodyConditionList) GetCount() *int32 {
	return s.Count
}

func (s *DescribeSasLeftConditionResponseBodyConditionList) GetId() *string {
	return s.Id
}

func (s *DescribeSasLeftConditionResponseBodyConditionList) GetName() *string {
	return s.Name
}

func (s *DescribeSasLeftConditionResponseBodyConditionList) SetCount(v int32) *DescribeSasLeftConditionResponseBodyConditionList {
	s.Count = &v
	return s
}

func (s *DescribeSasLeftConditionResponseBodyConditionList) SetId(v string) *DescribeSasLeftConditionResponseBodyConditionList {
	s.Id = &v
	return s
}

func (s *DescribeSasLeftConditionResponseBodyConditionList) SetName(v string) *DescribeSasLeftConditionResponseBodyConditionList {
	s.Name = &v
	return s
}

func (s *DescribeSasLeftConditionResponseBodyConditionList) Validate() error {
	return dara.Validate(s)
}
