// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSaeMsgByPodListRequest interface {
	dara.Model
	String() string
	GoString() string
	SetLang(v string) *DescribeSaeMsgByPodListRequest
	GetLang() *string
	SetPodIdList(v []*string) *DescribeSaeMsgByPodListRequest
	GetPodIdList() []*string
}

type DescribeSaeMsgByPodListRequest struct {
	// The message language. Valid values:
	//
	// - zh: Chinese.
	//
	// - en: English.
	//
	// Default value: zh.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The list of pod UIDs of the SAE instances to query. You can specify up to 50 pod UIDs.
	PodIdList []*string `json:"PodIdList,omitempty" xml:"PodIdList,omitempty" type:"Repeated"`
}

func (s DescribeSaeMsgByPodListRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeSaeMsgByPodListRequest) GoString() string {
	return s.String()
}

func (s *DescribeSaeMsgByPodListRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeSaeMsgByPodListRequest) GetPodIdList() []*string {
	return s.PodIdList
}

func (s *DescribeSaeMsgByPodListRequest) SetLang(v string) *DescribeSaeMsgByPodListRequest {
	s.Lang = &v
	return s
}

func (s *DescribeSaeMsgByPodListRequest) SetPodIdList(v []*string) *DescribeSaeMsgByPodListRequest {
	s.PodIdList = v
	return s
}

func (s *DescribeSaeMsgByPodListRequest) Validate() error {
	return dara.Validate(s)
}
