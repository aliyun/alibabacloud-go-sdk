// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentProgressResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *ListIncidentProgressResponseBody
	GetCode() *int32
	SetData(v []*ListIncidentProgressResponseBodyData) *ListIncidentProgressResponseBody
	GetData() []*ListIncidentProgressResponseBodyData
	SetMessage(v string) *ListIncidentProgressResponseBody
	GetMessage() *string
	SetRequestId(v string) *ListIncidentProgressResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListIncidentProgressResponseBody
	GetSuccess() *bool
}

type ListIncidentProgressResponseBody struct {
	Code *int32 `json:"Code,omitempty" xml:"Code,omitempty"`
	// 处理进展列表
	Data      []*ListIncidentProgressResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Repeated"`
	Message   *string                                 `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId *string                                 `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool                                   `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s ListIncidentProgressResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentProgressResponseBody) GoString() string {
	return s.String()
}

func (s *ListIncidentProgressResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *ListIncidentProgressResponseBody) GetData() []*ListIncidentProgressResponseBodyData {
	return s.Data
}

func (s *ListIncidentProgressResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListIncidentProgressResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListIncidentProgressResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListIncidentProgressResponseBody) SetCode(v int32) *ListIncidentProgressResponseBody {
	s.Code = &v
	return s
}

func (s *ListIncidentProgressResponseBody) SetData(v []*ListIncidentProgressResponseBodyData) *ListIncidentProgressResponseBody {
	s.Data = v
	return s
}

func (s *ListIncidentProgressResponseBody) SetMessage(v string) *ListIncidentProgressResponseBody {
	s.Message = &v
	return s
}

func (s *ListIncidentProgressResponseBody) SetRequestId(v string) *ListIncidentProgressResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListIncidentProgressResponseBody) SetSuccess(v bool) *ListIncidentProgressResponseBody {
	s.Success = &v
	return s
}

func (s *ListIncidentProgressResponseBody) Validate() error {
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

type ListIncidentProgressResponseBodyData struct {
	GmtCreateTimeStamp *int64 `json:"GmtCreateTimeStamp,omitempty" xml:"GmtCreateTimeStamp,omitempty"`
	// 事件单号
	PhdVid       *string                                           `json:"PhdVid,omitempty" xml:"PhdVid,omitempty"`
	ProgressDesc *ListIncidentProgressResponseBodyDataProgressDesc `json:"ProgressDesc,omitempty" xml:"ProgressDesc,omitempty" type:"Struct"`
}

func (s ListIncidentProgressResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentProgressResponseBodyData) GoString() string {
	return s.String()
}

func (s *ListIncidentProgressResponseBodyData) GetGmtCreateTimeStamp() *int64 {
	return s.GmtCreateTimeStamp
}

func (s *ListIncidentProgressResponseBodyData) GetPhdVid() *string {
	return s.PhdVid
}

func (s *ListIncidentProgressResponseBodyData) GetProgressDesc() *ListIncidentProgressResponseBodyDataProgressDesc {
	return s.ProgressDesc
}

func (s *ListIncidentProgressResponseBodyData) SetGmtCreateTimeStamp(v int64) *ListIncidentProgressResponseBodyData {
	s.GmtCreateTimeStamp = &v
	return s
}

func (s *ListIncidentProgressResponseBodyData) SetPhdVid(v string) *ListIncidentProgressResponseBodyData {
	s.PhdVid = &v
	return s
}

func (s *ListIncidentProgressResponseBodyData) SetProgressDesc(v *ListIncidentProgressResponseBodyDataProgressDesc) *ListIncidentProgressResponseBodyData {
	s.ProgressDesc = v
	return s
}

func (s *ListIncidentProgressResponseBodyData) Validate() error {
	if s.ProgressDesc != nil {
		if err := s.ProgressDesc.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListIncidentProgressResponseBodyDataProgressDesc struct {
	En *string `json:"En,omitempty" xml:"En,omitempty"`
	Zh *string `json:"Zh,omitempty" xml:"Zh,omitempty"`
}

func (s ListIncidentProgressResponseBodyDataProgressDesc) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentProgressResponseBodyDataProgressDesc) GoString() string {
	return s.String()
}

func (s *ListIncidentProgressResponseBodyDataProgressDesc) GetEn() *string {
	return s.En
}

func (s *ListIncidentProgressResponseBodyDataProgressDesc) GetZh() *string {
	return s.Zh
}

func (s *ListIncidentProgressResponseBodyDataProgressDesc) SetEn(v string) *ListIncidentProgressResponseBodyDataProgressDesc {
	s.En = &v
	return s
}

func (s *ListIncidentProgressResponseBodyDataProgressDesc) SetZh(v string) *ListIncidentProgressResponseBodyDataProgressDesc {
	s.Zh = &v
	return s
}

func (s *ListIncidentProgressResponseBodyDataProgressDesc) Validate() error {
	return dara.Validate(s)
}
