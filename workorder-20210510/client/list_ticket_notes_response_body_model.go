// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTicketNotesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *ListTicketNotesResponseBody
	GetCode() *int32
	SetData(v []*ListTicketNotesResponseBodyData) *ListTicketNotesResponseBody
	GetData() []*ListTicketNotesResponseBodyData
	SetMessage(v string) *ListTicketNotesResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListTicketNotesResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListTicketNotesResponseBody
	GetSuccess() *bool
}

type ListTicketNotesResponseBody struct {
	Code      *int32                             `json:"Code,omitempty" xml:"Code,omitempty"`
	Data      []*ListTicketNotesResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	Message   *string                            `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId *string                            `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool                              `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListTicketNotesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListTicketNotesResponseBody) GoString() string {
	return s.String()
}

func (s *ListTicketNotesResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *ListTicketNotesResponseBody) GetData() []*ListTicketNotesResponseBodyData {
	return s.Data
}

func (s *ListTicketNotesResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListTicketNotesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListTicketNotesResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListTicketNotesResponseBody) SetCode(v int32) *ListTicketNotesResponseBody {
	s.Code = &v
	return s
}

func (s *ListTicketNotesResponseBody) SetData(v []*ListTicketNotesResponseBodyData) *ListTicketNotesResponseBody {
	s.Data = v
	return s
}

func (s *ListTicketNotesResponseBody) SetMessage(v string) *ListTicketNotesResponseBody {
	s.Message = &v
	return s
}

func (s *ListTicketNotesResponseBody) SetRequestId(v string) *ListTicketNotesResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListTicketNotesResponseBody) SetSuccess(v bool) *ListTicketNotesResponseBody {
	s.Success = &v
	return s
}

func (s *ListTicketNotesResponseBody) Validate() error {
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

type ListTicketNotesResponseBodyData struct {
	CreateTime *int64                                   `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	DataInfo   *ListTicketNotesResponseBodyDataDataInfo `json:"DataInfo,omitempty" xml:"DataInfo,omitempty" type:"Struct"`
	DialogId   *int64                                   `json:"DialogId,omitempty" xml:"DialogId,omitempty"`
	Status     *int32                                   `json:"Status,omitempty" xml:"Status,omitempty"`
	Tip        *string                                  `json:"Tip,omitempty" xml:"Tip,omitempty"`
	Type       *int32                                   `json:"Type,omitempty" xml:"Type,omitempty"`
	UserInfo   *ListTicketNotesResponseBodyDataUserInfo `json:"UserInfo,omitempty" xml:"UserInfo,omitempty" type:"Struct"`
}

func (s ListTicketNotesResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListTicketNotesResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListTicketNotesResponseBodyData) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListTicketNotesResponseBodyData) GetDataInfo() *ListTicketNotesResponseBodyDataDataInfo {
	return s.DataInfo
}

func (s *ListTicketNotesResponseBodyData) GetDialogId() *int64 {
	return s.DialogId
}

func (s *ListTicketNotesResponseBodyData) GetStatus() *int32 {
	return s.Status
}

func (s *ListTicketNotesResponseBodyData) GetTip() *string {
	return s.Tip
}

func (s *ListTicketNotesResponseBodyData) GetType() *int32 {
	return s.Type
}

func (s *ListTicketNotesResponseBodyData) GetUserInfo() *ListTicketNotesResponseBodyDataUserInfo {
	return s.UserInfo
}

func (s *ListTicketNotesResponseBodyData) SetCreateTime(v int64) *ListTicketNotesResponseBodyData {
	s.CreateTime = &v
	return s
}

func (s *ListTicketNotesResponseBodyData) SetDataInfo(v *ListTicketNotesResponseBodyDataDataInfo) *ListTicketNotesResponseBodyData {
	s.DataInfo = v
	return s
}

func (s *ListTicketNotesResponseBodyData) SetDialogId(v int64) *ListTicketNotesResponseBodyData {
	s.DialogId = &v
	return s
}

func (s *ListTicketNotesResponseBodyData) SetStatus(v int32) *ListTicketNotesResponseBodyData {
	s.Status = &v
	return s
}

func (s *ListTicketNotesResponseBodyData) SetTip(v string) *ListTicketNotesResponseBodyData {
	s.Tip = &v
	return s
}

func (s *ListTicketNotesResponseBodyData) SetType(v int32) *ListTicketNotesResponseBodyData {
	s.Type = &v
	return s
}

func (s *ListTicketNotesResponseBodyData) SetUserInfo(v *ListTicketNotesResponseBodyDataUserInfo) *ListTicketNotesResponseBodyData {
	s.UserInfo = v
	return s
}

func (s *ListTicketNotesResponseBodyData) Validate() error {
	if s.DataInfo != nil {
		if err := s.DataInfo.Validate(); err != nil {
			return err
		}
	}
	if s.UserInfo != nil {
		if err := s.UserInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListTicketNotesResponseBodyDataDataInfo struct {
	Content *string `json:"Content,omitempty" xml:"Content,omitempty"`
	Schema  *string `json:"Schema,omitempty" xml:"Schema,omitempty"`
}

func (s ListTicketNotesResponseBodyDataDataInfo) String() string {
	return dara.Prettify(s)
}

func (s ListTicketNotesResponseBodyDataDataInfo) GoString() string {
	return s.String()
}

func (s *ListTicketNotesResponseBodyDataDataInfo) GetContent() *string {
	return s.Content
}

func (s *ListTicketNotesResponseBodyDataDataInfo) GetSchema() *string {
	return s.Schema
}

func (s *ListTicketNotesResponseBodyDataDataInfo) SetContent(v string) *ListTicketNotesResponseBodyDataDataInfo {
	s.Content = &v
	return s
}

func (s *ListTicketNotesResponseBodyDataDataInfo) SetSchema(v string) *ListTicketNotesResponseBodyDataDataInfo {
	s.Schema = &v
	return s
}

func (s *ListTicketNotesResponseBodyDataDataInfo) Validate() error {
	return dara.Validate(s)
}

type ListTicketNotesResponseBodyDataUserInfo struct {
	Role     *int32  `json:"Role,omitempty" xml:"Role,omitempty"`
	UserName *string `json:"UserName,omitempty" xml:"UserName,omitempty"`
}

func (s ListTicketNotesResponseBodyDataUserInfo) String() string {
	return dara.Prettify(s)
}

func (s ListTicketNotesResponseBodyDataUserInfo) GoString() string {
	return s.String()
}

func (s *ListTicketNotesResponseBodyDataUserInfo) GetRole() *int32 {
	return s.Role
}

func (s *ListTicketNotesResponseBodyDataUserInfo) GetUserName() *string {
	return s.UserName
}

func (s *ListTicketNotesResponseBodyDataUserInfo) SetRole(v int32) *ListTicketNotesResponseBodyDataUserInfo {
	s.Role = &v
	return s
}

func (s *ListTicketNotesResponseBodyDataUserInfo) SetUserName(v string) *ListTicketNotesResponseBodyDataUserInfo {
	s.UserName = &v
	return s
}

func (s *ListTicketNotesResponseBodyDataUserInfo) Validate() error {
	return dara.Validate(s)
}
