// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeSasEcsAttachMsgResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetEcsAttachMsgList(v []*DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList) *DescribeSasEcsAttachMsgResponseBody
	GetEcsAttachMsgList() []*DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList
	SetRequestId(v string) *DescribeSasEcsAttachMsgResponseBody
	GetRequestId() *string
	SetTotalCount(v int64) *DescribeSasEcsAttachMsgResponseBody
	GetTotalCount() *int64
}

type DescribeSasEcsAttachMsgResponseBody struct {
	// The list of RASP onboarding details for the ECS asset.
	EcsAttachMsgList []*DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList `json:"EcsAttachMsgList,omitempty" xml:"EcsAttachMsgList,omitempty" type:"Repeated"`
	// The request ID.
	//
	// example:
	//
	// DF0B5683-6BD3-5FDC-AC67-774F8414DF0A
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of onboarding detail records that meet the query conditions.
	//
	// example:
	//
	// 289
	TotalCount *int64 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s DescribeSasEcsAttachMsgResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasEcsAttachMsgResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeSasEcsAttachMsgResponseBody) GetEcsAttachMsgList() []*DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList {
	return s.EcsAttachMsgList
}

func (s *DescribeSasEcsAttachMsgResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeSasEcsAttachMsgResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *DescribeSasEcsAttachMsgResponseBody) SetEcsAttachMsgList(v []*DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList) *DescribeSasEcsAttachMsgResponseBody {
	s.EcsAttachMsgList = v
	return s
}

func (s *DescribeSasEcsAttachMsgResponseBody) SetRequestId(v string) *DescribeSasEcsAttachMsgResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeSasEcsAttachMsgResponseBody) SetTotalCount(v int64) *DescribeSasEcsAttachMsgResponseBody {
	s.TotalCount = &v
	return s
}

func (s *DescribeSasEcsAttachMsgResponseBody) Validate() error {
	if s.EcsAttachMsgList != nil {
		for _, item := range s.EcsAttachMsgList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList struct {
	// The RASP accessed state. Valid values:
	//
	// - 0: Success.
	//
	// - -1: Dynamic injection exception.
	//
	// - -2: No RASP instance exists for the corresponding PID.
	//
	// - -11: Dynamic installation timeout.
	//
	// example:
	//
	// 0
	AttachState *int32 `json:"AttachState,omitempty" xml:"AttachState,omitempty"`
	// The RASP onboarding time. The value is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1711555200
	AttachTime *int64 `json:"AttachTime,omitempty" xml:"AttachTime,omitempty"`
	// The command line used to start the process.
	//
	// example:
	//
	// java -jar app.jar
	CmdLine *string `json:"CmdLine,omitempty" xml:"CmdLine,omitempty"`
	// The exception information during the RASP onboarding process.
	//
	// example:
	//
	// Manually onboarded
	ErrorMsg *string `json:"ErrorMsg,omitempty" xml:"ErrorMsg,omitempty"`
	// The process ID.
	//
	// example:
	//
	// 12345
	Pid *int32 `json:"Pid,omitempty" xml:"Pid,omitempty"`
	// The raw onboarding information reported by the probe in text format.
	//
	// example:
	//
	// attach success
	RawMessage *string `json:"RawMessage,omitempty" xml:"RawMessage,omitempty"`
}

func (s DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList) String() string {
	return dara.Prettify(s)
}

func (s DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList) GoString() string {
	return s.String()
}

func (s *DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList) GetAttachState() *int32 {
	return s.AttachState
}

func (s *DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList) GetAttachTime() *int64 {
	return s.AttachTime
}

func (s *DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList) GetCmdLine() *string {
	return s.CmdLine
}

func (s *DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList) GetErrorMsg() *string {
	return s.ErrorMsg
}

func (s *DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList) GetPid() *int32 {
	return s.Pid
}

func (s *DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList) GetRawMessage() *string {
	return s.RawMessage
}

func (s *DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList) SetAttachState(v int32) *DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList {
	s.AttachState = &v
	return s
}

func (s *DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList) SetAttachTime(v int64) *DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList {
	s.AttachTime = &v
	return s
}

func (s *DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList) SetCmdLine(v string) *DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList {
	s.CmdLine = &v
	return s
}

func (s *DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList) SetErrorMsg(v string) *DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList {
	s.ErrorMsg = &v
	return s
}

func (s *DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList) SetPid(v int32) *DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList {
	s.Pid = &v
	return s
}

func (s *DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList) SetRawMessage(v string) *DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList {
	s.RawMessage = &v
	return s
}

func (s *DescribeSasEcsAttachMsgResponseBodyEcsAttachMsgList) Validate() error {
	return dara.Validate(s)
}
