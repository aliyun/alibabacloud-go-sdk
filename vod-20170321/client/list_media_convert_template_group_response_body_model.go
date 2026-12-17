// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMediaConvertTemplateGroupResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetMaxResults(v int32) *ListMediaConvertTemplateGroupResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListMediaConvertTemplateGroupResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListMediaConvertTemplateGroupResponseBody
	GetRequestId() *string
	SetTemplateGroupList(v []*ListMediaConvertTemplateGroupResponseBodyTemplateGroupList) *ListMediaConvertTemplateGroupResponseBody
	GetTemplateGroupList() []*ListMediaConvertTemplateGroupResponseBodyTemplateGroupList
	SetTotalCount(v int32) *ListMediaConvertTemplateGroupResponseBody
	GetTotalCount() *int32
}

type ListMediaConvertTemplateGroupResponseBody struct {
	// The maximum number of entries returned in the current request.
	//
	// example:
	//
	// 30
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The pagination cursor for the next page, in the format of page_N. If this parameter is not returned, all data has been read.
	//
	// example:
	//
	// page_2
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 25818875-5F78-4AF6-D7393642CA58****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The list of transcoding template groups.
	TemplateGroupList []*ListMediaConvertTemplateGroupResponseBodyTemplateGroupList `json:"TemplateGroupList,omitempty" xml:"TemplateGroupList,omitempty" type:"Repeated"`
	// The total number of transcoding template groups that meet the query conditions.
	//
	// example:
	//
	// 2
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListMediaConvertTemplateGroupResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListMediaConvertTemplateGroupResponseBody) GoString() string {
	return s.String()
}

func (s *ListMediaConvertTemplateGroupResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListMediaConvertTemplateGroupResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListMediaConvertTemplateGroupResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListMediaConvertTemplateGroupResponseBody) GetTemplateGroupList() []*ListMediaConvertTemplateGroupResponseBodyTemplateGroupList {
	return s.TemplateGroupList
}

func (s *ListMediaConvertTemplateGroupResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListMediaConvertTemplateGroupResponseBody) SetMaxResults(v int32) *ListMediaConvertTemplateGroupResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListMediaConvertTemplateGroupResponseBody) SetNextToken(v string) *ListMediaConvertTemplateGroupResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListMediaConvertTemplateGroupResponseBody) SetRequestId(v string) *ListMediaConvertTemplateGroupResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListMediaConvertTemplateGroupResponseBody) SetTemplateGroupList(v []*ListMediaConvertTemplateGroupResponseBodyTemplateGroupList) *ListMediaConvertTemplateGroupResponseBody {
	s.TemplateGroupList = v
	return s
}

func (s *ListMediaConvertTemplateGroupResponseBody) SetTotalCount(v int32) *ListMediaConvertTemplateGroupResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListMediaConvertTemplateGroupResponseBody) Validate() error {
	if s.TemplateGroupList != nil {
		for _, item := range s.TemplateGroupList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMediaConvertTemplateGroupResponseBodyTemplateGroupList struct {
	// The application ID. Default value: **app-1000000**. For more information, see [Multiple applications](https://help.aliyun.com/document_detail/113600.html).
	//
	// example:
	//
	// app-****
	AppId *string `json:"AppId,omitempty" xml:"AppId,omitempty"`
	// The creation time. The time is displayed in UTC in the yyyy-MM-ddTHH:mm:ssZ format.
	//
	// example:
	//
	// 2026-04-10T08:00:00Z
	CreationTime *string `json:"CreationTime,omitempty" xml:"CreationTime,omitempty"`
	// The group-level configuration.
	//
	// example:
	//
	// {"AutoStreamName":"{RunId}_master"}
	GroupConfig *string `json:"GroupConfig,omitempty" xml:"GroupConfig,omitempty"`
	// The modification time. The time is displayed in UTC in the yyyy-MM-ddTHH:mm:ssZ format.
	//
	// example:
	//
	// 2026-04-10T08:00:00Z
	ModifyTime *string `json:"ModifyTime,omitempty" xml:"ModifyTime,omitempty"`
	// The name of the transcoding template group.
	//
	// example:
	//
	// mcTemplateGroup
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The type of the template group. Valid values:
	//
	// - **Normal**: normal transcoding template group
	//
	// - **VideoPackage**: video packaging template group
	//
	// example:
	//
	// Normal
	TemplateType *string `json:"TemplateType,omitempty" xml:"TemplateType,omitempty"`
	// The ID of the transcoding template group.
	//
	// example:
	//
	// 4c71a339fe52b4fa6f4527****
	TranscodeTemplateGroupId *string `json:"TranscodeTemplateGroupId,omitempty" xml:"TranscodeTemplateGroupId,omitempty"`
}

func (s ListMediaConvertTemplateGroupResponseBodyTemplateGroupList) String() string {
	return dara.Prettify(s)
}

func (s ListMediaConvertTemplateGroupResponseBodyTemplateGroupList) GoString() string {
	return s.String()
}

func (s *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList) GetAppId() *string {
	return s.AppId
}

func (s *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList) GetCreationTime() *string {
	return s.CreationTime
}

func (s *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList) GetGroupConfig() *string {
	return s.GroupConfig
}

func (s *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList) GetModifyTime() *string {
	return s.ModifyTime
}

func (s *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList) GetName() *string {
	return s.Name
}

func (s *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList) GetTemplateType() *string {
	return s.TemplateType
}

func (s *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList) GetTranscodeTemplateGroupId() *string {
	return s.TranscodeTemplateGroupId
}

func (s *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList) SetAppId(v string) *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList {
	s.AppId = &v
	return s
}

func (s *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList) SetCreationTime(v string) *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList {
	s.CreationTime = &v
	return s
}

func (s *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList) SetGroupConfig(v string) *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList {
	s.GroupConfig = &v
	return s
}

func (s *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList) SetModifyTime(v string) *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList {
	s.ModifyTime = &v
	return s
}

func (s *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList) SetName(v string) *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList {
	s.Name = &v
	return s
}

func (s *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList) SetTemplateType(v string) *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList {
	s.TemplateType = &v
	return s
}

func (s *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList) SetTranscodeTemplateGroupId(v string) *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList {
	s.TranscodeTemplateGroupId = &v
	return s
}

func (s *ListMediaConvertTemplateGroupResponseBodyTemplateGroupList) Validate() error {
	return dara.Validate(s)
}
