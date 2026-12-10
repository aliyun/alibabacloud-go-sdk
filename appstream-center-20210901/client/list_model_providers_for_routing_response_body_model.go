// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListModelProvidersForRoutingResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *ListModelProvidersForRoutingResponseBodyData) *ListModelProvidersForRoutingResponseBody
	GetData() *ListModelProvidersForRoutingResponseBodyData
	SetRequestId(v string) *ListModelProvidersForRoutingResponseBody
	GetRequestId() *string
}

type ListModelProvidersForRoutingResponseBody struct {
	// The candidate results of the current query.
	//
	// example:
	//
	// {"ProviderList":[{"ProviderName":"seedance","Name":"Seedance","ProviderType":"Managed"}]}
	Data *ListModelProvidersForRoutingResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The request ID, which uniquely identifies the request.
	//
	// example:
	//
	// XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListModelProvidersForRoutingResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListModelProvidersForRoutingResponseBody) GoString() string {
	return s.String()
}

func (s *ListModelProvidersForRoutingResponseBody) GetData() *ListModelProvidersForRoutingResponseBodyData {
	return s.Data
}

func (s *ListModelProvidersForRoutingResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListModelProvidersForRoutingResponseBody) SetData(v *ListModelProvidersForRoutingResponseBodyData) *ListModelProvidersForRoutingResponseBody {
	s.Data = v
	return s
}

func (s *ListModelProvidersForRoutingResponseBody) SetRequestId(v string) *ListModelProvidersForRoutingResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListModelProvidersForRoutingResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListModelProvidersForRoutingResponseBodyData struct {
	// The additional third-party providers available for the current scenario.
	//
	// example:
	//
	// [{"ProviderName":"seedance","Name":"Seedance","ProviderType":"Managed"}]
	ProviderList []*ListModelProvidersForRoutingResponseBodyDataProviderList `json:"ProviderList,omitempty" xml:"ProviderList,omitempty" type:"Repeated"`
}

func (s ListModelProvidersForRoutingResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListModelProvidersForRoutingResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListModelProvidersForRoutingResponseBodyData) GetProviderList() []*ListModelProvidersForRoutingResponseBodyDataProviderList {
	return s.ProviderList
}

func (s *ListModelProvidersForRoutingResponseBodyData) SetProviderList(v []*ListModelProvidersForRoutingResponseBodyDataProviderList) *ListModelProvidersForRoutingResponseBodyData {
	s.ProviderList = v
	return s
}

func (s *ListModelProvidersForRoutingResponseBodyData) Validate() error {
	if s.ProviderList != nil {
		for _, item := range s.ProviderList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListModelProvidersForRoutingResponseBodyDataProviderList struct {
	// The display name of the provider.
	//
	// example:
	//
	// Seedance
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The provider code used to query candidate models.
	//
	// example:
	//
	// seedance
	ProviderName *string `json:"ProviderName,omitempty" xml:"ProviderName,omitempty"`
	// The type of the provider.
	//
	// example:
	//
	// Managed
	ProviderType *string `json:"ProviderType,omitempty" xml:"ProviderType,omitempty"`
}

func (s ListModelProvidersForRoutingResponseBodyDataProviderList) String() string {
	return dara.Prettify(s)
}

func (s ListModelProvidersForRoutingResponseBodyDataProviderList) GoString() string {
	return s.String()
}

func (s *ListModelProvidersForRoutingResponseBodyDataProviderList) GetName() *string {
	return s.Name
}

func (s *ListModelProvidersForRoutingResponseBodyDataProviderList) GetProviderName() *string {
	return s.ProviderName
}

func (s *ListModelProvidersForRoutingResponseBodyDataProviderList) GetProviderType() *string {
	return s.ProviderType
}

func (s *ListModelProvidersForRoutingResponseBodyDataProviderList) SetName(v string) *ListModelProvidersForRoutingResponseBodyDataProviderList {
	s.Name = &v
	return s
}

func (s *ListModelProvidersForRoutingResponseBodyDataProviderList) SetProviderName(v string) *ListModelProvidersForRoutingResponseBodyDataProviderList {
	s.ProviderName = &v
	return s
}

func (s *ListModelProvidersForRoutingResponseBodyDataProviderList) SetProviderType(v string) *ListModelProvidersForRoutingResponseBodyDataProviderList {
	s.ProviderType = &v
	return s
}

func (s *ListModelProvidersForRoutingResponseBodyDataProviderList) Validate() error {
	return dara.Validate(s)
}
