// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSupportedRegionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *ListSupportedRegionsResponseBody
	GetCode() *int32
	SetData(v []*ListSupportedRegionsResponseBodyData) *ListSupportedRegionsResponseBody
	GetData() []*ListSupportedRegionsResponseBodyData
	SetMessage(v string) *ListSupportedRegionsResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListSupportedRegionsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListSupportedRegionsResponseBody
	GetSuccess() *bool
}

type ListSupportedRegionsResponseBody struct {
	Code *int32 `json:"Code,omitempty" xml:"Code,omitempty"`
	// 地域数据集
	Data      []*ListSupportedRegionsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	Message   *string                                 `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId *string                                 `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool                                   `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListSupportedRegionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSupportedRegionsResponseBody) GoString() string {
	return s.String()
}

func (s *ListSupportedRegionsResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *ListSupportedRegionsResponseBody) GetData() []*ListSupportedRegionsResponseBodyData {
	return s.Data
}

func (s *ListSupportedRegionsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListSupportedRegionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSupportedRegionsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListSupportedRegionsResponseBody) SetCode(v int32) *ListSupportedRegionsResponseBody {
	s.Code = &v
	return s
}

func (s *ListSupportedRegionsResponseBody) SetData(v []*ListSupportedRegionsResponseBodyData) *ListSupportedRegionsResponseBody {
	s.Data = v
	return s
}

func (s *ListSupportedRegionsResponseBody) SetMessage(v string) *ListSupportedRegionsResponseBody {
	s.Message = &v
	return s
}

func (s *ListSupportedRegionsResponseBody) SetRequestId(v string) *ListSupportedRegionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSupportedRegionsResponseBody) SetSuccess(v bool) *ListSupportedRegionsResponseBody {
	s.Success = &v
	return s
}

func (s *ListSupportedRegionsResponseBody) Validate() error {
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

type ListSupportedRegionsResponseBodyData struct {
	RegionCode *string                                         `json:"RegionCode,omitempty" xml:"RegionCode,omitempty"`
	RegionName *ListSupportedRegionsResponseBodyDataRegionName `json:"RegionName,omitempty" xml:"RegionName,omitempty" type:"Struct"`
}

func (s ListSupportedRegionsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListSupportedRegionsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListSupportedRegionsResponseBodyData) GetRegionCode() *string {
	return s.RegionCode
}

func (s *ListSupportedRegionsResponseBodyData) GetRegionName() *ListSupportedRegionsResponseBodyDataRegionName {
	return s.RegionName
}

func (s *ListSupportedRegionsResponseBodyData) SetRegionCode(v string) *ListSupportedRegionsResponseBodyData {
	s.RegionCode = &v
	return s
}

func (s *ListSupportedRegionsResponseBodyData) SetRegionName(v *ListSupportedRegionsResponseBodyDataRegionName) *ListSupportedRegionsResponseBodyData {
	s.RegionName = v
	return s
}

func (s *ListSupportedRegionsResponseBodyData) Validate() error {
	if s.RegionName != nil {
		if err := s.RegionName.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListSupportedRegionsResponseBodyDataRegionName struct {
	En *string `json:"En,omitempty" xml:"En,omitempty"`
	Zh *string `json:"Zh,omitempty" xml:"Zh,omitempty"`
}

func (s ListSupportedRegionsResponseBodyDataRegionName) String() string {
	return dara.Prettify(s)
}

func (s ListSupportedRegionsResponseBodyDataRegionName) GoString() string {
	return s.String()
}

func (s *ListSupportedRegionsResponseBodyDataRegionName) GetEn() *string {
	return s.En
}

func (s *ListSupportedRegionsResponseBodyDataRegionName) GetZh() *string {
	return s.Zh
}

func (s *ListSupportedRegionsResponseBodyDataRegionName) SetEn(v string) *ListSupportedRegionsResponseBodyDataRegionName {
	s.En = &v
	return s
}

func (s *ListSupportedRegionsResponseBodyDataRegionName) SetZh(v string) *ListSupportedRegionsResponseBodyDataRegionName {
	s.Zh = &v
	return s
}

func (s *ListSupportedRegionsResponseBodyDataRegionName) Validate() error {
	return dara.Validate(s)
}
