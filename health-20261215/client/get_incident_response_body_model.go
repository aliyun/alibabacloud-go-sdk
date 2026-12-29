// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetIncidentResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v int32) *GetIncidentResponseBody
	GetCode() *int32
	SetData(v *GetIncidentResponseBodyData) *GetIncidentResponseBody
	GetData() *GetIncidentResponseBodyData
	SetMessage(v string) *GetIncidentResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetIncidentResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetIncidentResponseBody
	GetSuccess() *bool
}

type GetIncidentResponseBody struct {
	Code *int32 `json:"Code,omitempty" xml:"Code,omitempty"`
	// 事件基础信息
	Data      *GetIncidentResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	Message   *string                      `json:"Message,omitempty" xml:"Message,omitempty"`
	RequestId *string                      `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	Success   *bool                        `json:"Success,omitempty" xml:"Success,omitempty"`
}

func (s GetIncidentResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetIncidentResponseBody) GoString() string {
	return s.String()
}

func (s *GetIncidentResponseBody) GetCode() *int32 {
	return s.Code
}

func (s *GetIncidentResponseBody) GetData() *GetIncidentResponseBodyData {
	return s.Data
}

func (s *GetIncidentResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetIncidentResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetIncidentResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetIncidentResponseBody) SetCode(v int32) *GetIncidentResponseBody {
	s.Code = &v
	return s
}

func (s *GetIncidentResponseBody) SetData(v *GetIncidentResponseBodyData) *GetIncidentResponseBody {
	s.Data = v
	return s
}

func (s *GetIncidentResponseBody) SetMessage(v string) *GetIncidentResponseBody {
	s.Message = &v
	return s
}

func (s *GetIncidentResponseBody) SetRequestId(v string) *GetIncidentResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetIncidentResponseBody) SetSuccess(v bool) *GetIncidentResponseBody {
	s.Success = &v
	return s
}

func (s *GetIncidentResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetIncidentResponseBodyData struct {
	EndTimeStamp        *int64 `json:"EndTimeStamp,omitempty" xml:"EndTimeStamp,omitempty"`
	LastUpdateTimeStamp *int64 `json:"LastUpdateTimeStamp,omitempty" xml:"LastUpdateTimeStamp,omitempty"`
	// 事件类型，service_failure为服务异常
	PhdType        *string `json:"PhdType,omitempty" xml:"PhdType,omitempty"`
	StartTimeStamp *int64  `json:"StartTimeStamp,omitempty" xml:"StartTimeStamp,omitempty"`
	// 状态，1处理中，2已完成
	Status *int32                            `json:"Status,omitempty" xml:"Status,omitempty"`
	Title  *GetIncidentResponseBodyDataTitle `json:"Title,omitempty" xml:"Title,omitempty" type:"Struct"`
	// 事件单号
	Vid *string `json:"Vid,omitempty" xml:"Vid,omitempty"`
}

func (s GetIncidentResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetIncidentResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetIncidentResponseBodyData) GetEndTimeStamp() *int64 {
	return s.EndTimeStamp
}

func (s *GetIncidentResponseBodyData) GetLastUpdateTimeStamp() *int64 {
	return s.LastUpdateTimeStamp
}

func (s *GetIncidentResponseBodyData) GetPhdType() *string {
	return s.PhdType
}

func (s *GetIncidentResponseBodyData) GetStartTimeStamp() *int64 {
	return s.StartTimeStamp
}

func (s *GetIncidentResponseBodyData) GetStatus() *int32 {
	return s.Status
}

func (s *GetIncidentResponseBodyData) GetTitle() *GetIncidentResponseBodyDataTitle {
	return s.Title
}

func (s *GetIncidentResponseBodyData) GetVid() *string {
	return s.Vid
}

func (s *GetIncidentResponseBodyData) SetEndTimeStamp(v int64) *GetIncidentResponseBodyData {
	s.EndTimeStamp = &v
	return s
}

func (s *GetIncidentResponseBodyData) SetLastUpdateTimeStamp(v int64) *GetIncidentResponseBodyData {
	s.LastUpdateTimeStamp = &v
	return s
}

func (s *GetIncidentResponseBodyData) SetPhdType(v string) *GetIncidentResponseBodyData {
	s.PhdType = &v
	return s
}

func (s *GetIncidentResponseBodyData) SetStartTimeStamp(v int64) *GetIncidentResponseBodyData {
	s.StartTimeStamp = &v
	return s
}

func (s *GetIncidentResponseBodyData) SetStatus(v int32) *GetIncidentResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetIncidentResponseBodyData) SetTitle(v *GetIncidentResponseBodyDataTitle) *GetIncidentResponseBodyData {
	s.Title = v
	return s
}

func (s *GetIncidentResponseBodyData) SetVid(v string) *GetIncidentResponseBodyData {
	s.Vid = &v
	return s
}

func (s *GetIncidentResponseBodyData) Validate() error {
	if s.Title != nil {
		if err := s.Title.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetIncidentResponseBodyDataTitle struct {
	En *string `json:"En,omitempty" xml:"En,omitempty"`
	Zh *string `json:"Zh,omitempty" xml:"Zh,omitempty"`
}

func (s GetIncidentResponseBodyDataTitle) String() string {
	return dara.Prettify(s)
}

func (s GetIncidentResponseBodyDataTitle) GoString() string {
	return s.String()
}

func (s *GetIncidentResponseBodyDataTitle) GetEn() *string {
	return s.En
}

func (s *GetIncidentResponseBodyDataTitle) GetZh() *string {
	return s.Zh
}

func (s *GetIncidentResponseBodyDataTitle) SetEn(v string) *GetIncidentResponseBodyDataTitle {
	s.En = &v
	return s
}

func (s *GetIncidentResponseBodyDataTitle) SetZh(v string) *GetIncidentResponseBodyDataTitle {
	s.Zh = &v
	return s
}

func (s *GetIncidentResponseBodyDataTitle) Validate() error {
	return dara.Validate(s)
}
