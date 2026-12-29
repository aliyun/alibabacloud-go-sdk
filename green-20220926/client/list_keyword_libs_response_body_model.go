// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListKeywordLibsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *ListKeywordLibsResponseBody
	GetCode() *int32
	SetData(v []*ListKeywordLibsResponseBodyData) *ListKeywordLibsResponseBody
	GetData() []*ListKeywordLibsResponseBodyData
	SetMsg(v string) *ListKeywordLibsResponseBody
	GetMsg() *string
	SetRequestId(v string) *ListKeywordLibsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListKeywordLibsResponseBody
	GetSuccess() *bool
}

type ListKeywordLibsResponseBody struct {
	// The error code.
	//
	// example:
	//
	// 200
	Code *int32 `json:"Code,omitempty" xml:"Code,omitempty"`
	// The returned data.
	Data []*ListKeywordLibsResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	// The detailed description of the error code.
	//
	// example:
	//
	// OK
	Msg *string `json:"Msg,omitempty" xml:"Msg,omitempty"`
	// The ID assigned by the backend to uniquely identify the request. You can use this ID to troubleshoot issues.
	//
	// example:
	//
	// AAAAAA-BBBB-CCCCC-DDDD-EEEEEEEE****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Indicates whether the request was successful.
	//
	// example:
	//
	// True
	Success *bool `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListKeywordLibsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListKeywordLibsResponseBody) GoString() string {
	return s.String()
}

func (s *ListKeywordLibsResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *ListKeywordLibsResponseBody) GetData() []*ListKeywordLibsResponseBodyData {
	return s.Data
}

func (s *ListKeywordLibsResponseBody) GetMsg() *string {
	return s.Msg
}

func (s *ListKeywordLibsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListKeywordLibsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListKeywordLibsResponseBody) SetCode(v int32) *ListKeywordLibsResponseBody {
	s.Code = &v
	return s
}

func (s *ListKeywordLibsResponseBody) SetData(v []*ListKeywordLibsResponseBodyData) *ListKeywordLibsResponseBody {
	s.Data = v
	return s
}

func (s *ListKeywordLibsResponseBody) SetMsg(v string) *ListKeywordLibsResponseBody {
	s.Msg = &v
	return s
}

func (s *ListKeywordLibsResponseBody) SetRequestId(v string) *ListKeywordLibsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListKeywordLibsResponseBody) SetSuccess(v bool) *ListKeywordLibsResponseBody {
	s.Success = &v
	return s
}

func (s *ListKeywordLibsResponseBody) Validate() error {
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

type ListKeywordLibsResponseBodyData struct {
	// Specifies whether to enable the distance limit for combined words.
	DistanceEnabled *bool `json:"DistanceEnabled,omitempty" xml:"DistanceEnabled,omitempty"`
	// The distance between combined words, which is the maximum number of characters allowed between keywords in a combined word (&). Valid values: 1 to 20000. If the distance limit is enabled but not explicitly set, the default value is 20. If the distance limit is disabled, the value is null.
	//
	// example:
	//
	// 20
	DistanceValue *int32 `json:"DistanceValue,omitempty" xml:"DistanceValue,omitempty"`
	// The update time.
	//
	// example:
	//
	// 2022-11-30 16:30:29
	GmtModified *string `json:"GmtModified,omitempty" xml:"GmtModified,omitempty"`
	// The number of keywords.
	//
	// example:
	//
	// 10
	KeywordCount *string `json:"KeywordCount,omitempty" xml:"KeywordCount,omitempty"`
	// The library ID.
	//
	// example:
	//
	// custom_xxxxx
	LibId *string `json:"LibId,omitempty" xml:"LibId,omitempty"`
	// The library name.
	//
	// example:
	//
	// Test
	LibName *string `json:"LibName,omitempty" xml:"LibName,omitempty"`
	// The match mode. A value of sentence indicates an exact match, where a hit occurs only when the text exactly matches the keyword. A value of contain indicates a partial match, where a hit occurs when the text contains the keyword. Default value: contain.
	//
	// example:
	//
	// contain
	MatchMode *string `json:"MatchMode,omitempty" xml:"MatchMode,omitempty"`
	// The library preprocessing list. If ServiceCode is not specified or not configured, an empty array is returned.
	PreprocessList []*string `json:"PreprocessList,omitempty" xml:"PreprocessList,omitempty" type:"Repeated"`
	// The associated services.
	//
	// example:
	//
	// service1,service2
	ServiceCodes *string `json:"ServiceCodes,omitempty" xml:"ServiceCodes,omitempty"`
	// The Alibaba Cloud account UID.
	//
	// example:
	//
	// 19964*****086772
	Uid *string `json:"Uid,omitempty" xml:"Uid,omitempty"`
}

func (s ListKeywordLibsResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListKeywordLibsResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListKeywordLibsResponseBodyData) GetDistanceEnabled() *bool {
	return s.DistanceEnabled
}

func (s *ListKeywordLibsResponseBodyData) GetDistanceValue() *int32 {
	return s.DistanceValue
}

func (s *ListKeywordLibsResponseBodyData) GetGmtModified() *string {
	return s.GmtModified
}

func (s *ListKeywordLibsResponseBodyData) GetKeywordCount() *string {
	return s.KeywordCount
}

func (s *ListKeywordLibsResponseBodyData) GetLibId() *string {
	return s.LibId
}

func (s *ListKeywordLibsResponseBodyData) GetLibName() *string {
	return s.LibName
}

func (s *ListKeywordLibsResponseBodyData) GetMatchMode() *string {
	return s.MatchMode
}

func (s *ListKeywordLibsResponseBodyData) GetPreprocessList() []*string {
	return s.PreprocessList
}

func (s *ListKeywordLibsResponseBodyData) GetServiceCodes() *string {
	return s.ServiceCodes
}

func (s *ListKeywordLibsResponseBodyData) GetUid() *string {
	return s.Uid
}

func (s *ListKeywordLibsResponseBodyData) SetDistanceEnabled(v bool) *ListKeywordLibsResponseBodyData {
	s.DistanceEnabled = &v
	return s
}

func (s *ListKeywordLibsResponseBodyData) SetDistanceValue(v int32) *ListKeywordLibsResponseBodyData {
	s.DistanceValue = &v
	return s
}

func (s *ListKeywordLibsResponseBodyData) SetGmtModified(v string) *ListKeywordLibsResponseBodyData {
	s.GmtModified = &v
	return s
}

func (s *ListKeywordLibsResponseBodyData) SetKeywordCount(v string) *ListKeywordLibsResponseBodyData {
	s.KeywordCount = &v
	return s
}

func (s *ListKeywordLibsResponseBodyData) SetLibId(v string) *ListKeywordLibsResponseBodyData {
	s.LibId = &v
	return s
}

func (s *ListKeywordLibsResponseBodyData) SetLibName(v string) *ListKeywordLibsResponseBodyData {
	s.LibName = &v
	return s
}

func (s *ListKeywordLibsResponseBodyData) SetMatchMode(v string) *ListKeywordLibsResponseBodyData {
	s.MatchMode = &v
	return s
}

func (s *ListKeywordLibsResponseBodyData) SetPreprocessList(v []*string) *ListKeywordLibsResponseBodyData {
	s.PreprocessList = v
	return s
}

func (s *ListKeywordLibsResponseBodyData) SetServiceCodes(v string) *ListKeywordLibsResponseBodyData {
	s.ServiceCodes = &v
	return s
}

func (s *ListKeywordLibsResponseBodyData) SetUid(v string) *ListKeywordLibsResponseBodyData {
	s.Uid = &v
	return s
}

func (s *ListKeywordLibsResponseBodyData) Validate() error {
	return dara.Validate(s)
}
