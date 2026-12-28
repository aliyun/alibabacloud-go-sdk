// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetRLLogContextResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAnchorIndex(v int32) *GetRLLogContextResponseBody
	GetAnchorIndex() *int32
	SetJobId(v string) *GetRLLogContextResponseBody
	GetJobId() *string
	SetLines(v []*RLLogContextLine) *GetRLLogContextResponseBody
	GetLines() []*RLLogContextLine
	SetMode(v string) *GetRLLogContextResponseBody
	GetMode() *string
	SetRequestId(v string) *GetRLLogContextResponseBody
	GetRequestId() *string
	SetTruncated(v bool) *GetRLLogContextResponseBody
	GetTruncated() *bool
}

type GetRLLogContextResponseBody struct {
	// The index of the anchor line in Lines. This value is empty if the fallback path does not match the anchor line, in which case Lines contains all lines in the window.
	//
	// example:
	//
	// 100
	AnchorIndex *int32 `json:"AnchorIndex,omitempty" xml:"AnchorIndex,omitempty"`
	// The job ID.
	//
	// example:
	//
	// dlc-20210126170216-xxxxxxxx
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The context lines in ascending order of time.
	Lines []*RLLogContextLine `json:"Lines,omitempty" xml:"Lines,omitempty" type:"Repeated"`
	// The log location method, which can be agent_collect_time for the exact path or raw_time_cluster for the fallback path.
	//
	// example:
	//
	// agent_collect_time
	Mode *string `json:"Mode,omitempty" xml:"Mode,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// Specifies whether the number of original lines in the fallback path has reached the upper limit of 5,000.
	//
	// example:
	//
	// False
	Truncated *bool `json:"Truncated,omitempty" xml:"Truncated,omitempty"`
}

func (s GetRLLogContextResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetRLLogContextResponseBody) GoString() string {
	return s.String()
}

func (s *GetRLLogContextResponseBody) GetAnchorIndex() *int32 {
	return s.AnchorIndex
}

func (s *GetRLLogContextResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *GetRLLogContextResponseBody) GetLines() []*RLLogContextLine {
	return s.Lines
}

func (s *GetRLLogContextResponseBody) GetMode() *string {
	return s.Mode
}

func (s *GetRLLogContextResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetRLLogContextResponseBody) GetTruncated() *bool {
	return s.Truncated
}

func (s *GetRLLogContextResponseBody) SetAnchorIndex(v int32) *GetRLLogContextResponseBody {
	s.AnchorIndex = &v
	return s
}

func (s *GetRLLogContextResponseBody) SetJobId(v string) *GetRLLogContextResponseBody {
	s.JobId = &v
	return s
}

func (s *GetRLLogContextResponseBody) SetLines(v []*RLLogContextLine) *GetRLLogContextResponseBody {
	s.Lines = v
	return s
}

func (s *GetRLLogContextResponseBody) SetMode(v string) *GetRLLogContextResponseBody {
	s.Mode = &v
	return s
}

func (s *GetRLLogContextResponseBody) SetRequestId(v string) *GetRLLogContextResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetRLLogContextResponseBody) SetTruncated(v bool) *GetRLLogContextResponseBody {
	s.Truncated = &v
	return s
}

func (s *GetRLLogContextResponseBody) Validate() error {
	if s.Lines != nil {
		for _, item := range s.Lines {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
