// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSaeMsgByPodListResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetPodAccessRaspList(v []*DescribeSaeMsgByPodListResponseBodyPodAccessRaspList) *DescribeSaeMsgByPodListResponseBody
	GetPodAccessRaspList() []*DescribeSaeMsgByPodListResponseBodyPodAccessRaspList
	SetRequestId(v string) *DescribeSaeMsgByPodListResponseBody
	GetRequestId() *string
}

type DescribeSaeMsgByPodListResponseBody struct {
	// The list of RASP accessed states of the SAE instance pods.
	PodAccessRaspList []*DescribeSaeMsgByPodListResponseBodyPodAccessRaspList `json:"PodAccessRaspList,omitempty" xml:"PodAccessRaspList,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// DF0B5683-6BD3-5FDC-AC67-774F8414DF0A
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s DescribeSaeMsgByPodListResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSaeMsgByPodListResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSaeMsgByPodListResponseBody) GetPodAccessRaspList() []*DescribeSaeMsgByPodListResponseBodyPodAccessRaspList {
	return s.PodAccessRaspList
}

func (s *DescribeSaeMsgByPodListResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSaeMsgByPodListResponseBody) SetPodAccessRaspList(v []*DescribeSaeMsgByPodListResponseBodyPodAccessRaspList) *DescribeSaeMsgByPodListResponseBody {
	s.PodAccessRaspList = v
	return s
}

func (s *DescribeSaeMsgByPodListResponseBody) SetRequestId(v string) *DescribeSaeMsgByPodListResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSaeMsgByPodListResponseBody) Validate() error {
	if s.PodAccessRaspList != nil {
		for _, item := range s.PodAccessRaspList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSaeMsgByPodListResponseBodyPodAccessRaspList struct {
	// Indicates whether the pod is integrated with Runtime Application Self-Protection (RASP). Valid values:
	//
	// - true: Integrated.
	//
	// - false: Not integrated.
	AccessRaspState *bool `json:"AccessRaspState,omitempty" xml:"AccessRaspState,omitempty"`
	// The pod UID of the SAE instance.
	//
	// example:
	//
	// pod-id-test
	PodId *string `json:"PodId,omitempty" xml:"PodId,omitempty"`
}

func (s DescribeSaeMsgByPodListResponseBodyPodAccessRaspList) String() string {
	return dara.Prettify(s)
}

func (s DescribeSaeMsgByPodListResponseBodyPodAccessRaspList) GoString() string {
	return s.String()
}

func (s *DescribeSaeMsgByPodListResponseBodyPodAccessRaspList) GetAccessRaspState() *bool {
	return s.AccessRaspState
}

func (s *DescribeSaeMsgByPodListResponseBodyPodAccessRaspList) GetPodId() *string {
	return s.PodId
}

func (s *DescribeSaeMsgByPodListResponseBodyPodAccessRaspList) SetAccessRaspState(v bool) *DescribeSaeMsgByPodListResponseBodyPodAccessRaspList {
	s.AccessRaspState = &v
	return s
}

func (s *DescribeSaeMsgByPodListResponseBodyPodAccessRaspList) SetPodId(v string) *DescribeSaeMsgByPodListResponseBodyPodAccessRaspList {
	s.PodId = &v
	return s
}

func (s *DescribeSaeMsgByPodListResponseBodyPodAccessRaspList) Validate() error {
	return dara.Validate(s)
}
