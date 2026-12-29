// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentImpactRegionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *ListIncidentImpactRegionsResponseBody
	GetCode() *int32
	SetData(v []*ListIncidentImpactRegionsResponseBodyData) *ListIncidentImpactRegionsResponseBody
	GetData() []*ListIncidentImpactRegionsResponseBodyData
	SetMessage(v string) *ListIncidentImpactRegionsResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListIncidentImpactRegionsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListIncidentImpactRegionsResponseBody
	GetSuccess() *bool
}

type ListIncidentImpactRegionsResponseBody struct {
	Code *int32 `json:"Code,omitempty" xml:"Code,omitempty"`
	// 影响地域列表
	Data      []*ListIncidentImpactRegionsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	Message   *string                                      `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId *string                                      `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool                                        `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListIncidentImpactRegionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentImpactRegionsResponseBody) GoString() string {
	return s.String()
}

func (s *ListIncidentImpactRegionsResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *ListIncidentImpactRegionsResponseBody) GetData() []*ListIncidentImpactRegionsResponseBodyData {
	return s.Data
}

func (s *ListIncidentImpactRegionsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListIncidentImpactRegionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListIncidentImpactRegionsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListIncidentImpactRegionsResponseBody) SetCode(v int32) *ListIncidentImpactRegionsResponseBody {
	s.Code = &v
	return s
}

func (s *ListIncidentImpactRegionsResponseBody) SetData(v []*ListIncidentImpactRegionsResponseBodyData) *ListIncidentImpactRegionsResponseBody {
	s.Data = v
	return s
}

func (s *ListIncidentImpactRegionsResponseBody) SetMessage(v string) *ListIncidentImpactRegionsResponseBody {
	s.Message = &v
	return s
}

func (s *ListIncidentImpactRegionsResponseBody) SetRequestId(v string) *ListIncidentImpactRegionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListIncidentImpactRegionsResponseBody) SetSuccess(v bool) *ListIncidentImpactRegionsResponseBody {
	s.Success = &v
	return s
}

func (s *ListIncidentImpactRegionsResponseBody) Validate() error {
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

type ListIncidentImpactRegionsResponseBodyData struct {
	RegionCode *string                                              `json:"RegionCode,omitempty" xml:"RegionCode,omitempty"`
	RegionName *ListIncidentImpactRegionsResponseBodyDataRegionName `json:"RegionName,omitempty" xml:"RegionName,omitempty" type:"Struct"`
}

func (s ListIncidentImpactRegionsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentImpactRegionsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListIncidentImpactRegionsResponseBodyData) GetRegionCode() *string {
	return s.RegionCode
}

func (s *ListIncidentImpactRegionsResponseBodyData) GetRegionName() *ListIncidentImpactRegionsResponseBodyDataRegionName {
	return s.RegionName
}

func (s *ListIncidentImpactRegionsResponseBodyData) SetRegionCode(v string) *ListIncidentImpactRegionsResponseBodyData {
	s.RegionCode = &v
	return s
}

func (s *ListIncidentImpactRegionsResponseBodyData) SetRegionName(v *ListIncidentImpactRegionsResponseBodyDataRegionName) *ListIncidentImpactRegionsResponseBodyData {
	s.RegionName = v
	return s
}

func (s *ListIncidentImpactRegionsResponseBodyData) Validate() error {
	if s.RegionName != nil {
		if err := s.RegionName.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListIncidentImpactRegionsResponseBodyDataRegionName struct {
	En *string `json:"En,omitempty" xml:"En,omitempty"`
	Zh *string `json:"Zh,omitempty" xml:"Zh,omitempty"`
}

func (s ListIncidentImpactRegionsResponseBodyDataRegionName) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentImpactRegionsResponseBodyDataRegionName) GoString() string {
	return s.String()
}

func (s *ListIncidentImpactRegionsResponseBodyDataRegionName) GetEn() *string {
	return s.En
}

func (s *ListIncidentImpactRegionsResponseBodyDataRegionName) GetZh() *string {
	return s.Zh
}

func (s *ListIncidentImpactRegionsResponseBodyDataRegionName) SetEn(v string) *ListIncidentImpactRegionsResponseBodyDataRegionName {
	s.En = &v
	return s
}

func (s *ListIncidentImpactRegionsResponseBodyDataRegionName) SetZh(v string) *ListIncidentImpactRegionsResponseBodyDataRegionName {
	s.Zh = &v
	return s
}

func (s *ListIncidentImpactRegionsResponseBodyDataRegionName) Validate() error {
	return dara.Validate(s)
}
