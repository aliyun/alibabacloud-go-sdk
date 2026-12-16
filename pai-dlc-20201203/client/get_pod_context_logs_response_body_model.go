// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPodContextLogsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *GetPodContextLogsResponseBody
	GetJobId() *string
	SetLogs(v []*LogInfo) *GetPodContextLogsResponseBody
	GetLogs() []*LogInfo
	SetPodId(v string) *GetPodContextLogsResponseBody
	GetPodId() *string
	SetRequestId(v string) *GetPodContextLogsResponseBody
	GetRequestId() *string
}

type GetPodContextLogsResponseBody struct {
	// The ID of the job.
	//
	// example:
	//
	// dlcxxxxxx
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The list of DLC job logs returned by this query.
	Logs []*LogInfo `json:"Logs,omitempty" xml:"Logs,omitempty" type:"Repeated"`
	// The ID of the task node to which the log to be queried belongs.
	//
	// example:
	//
	// dlcxxxxxx-master-0
	PodId *string `json:"PodId,omitempty" xml:"PodId,omitempty"`
	// The ID of the request, which is used for diagnostics and troubleshooting.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetPodContextLogsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetPodContextLogsResponseBody) GoString() string {
	return s.String()
}

func (s *GetPodContextLogsResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *GetPodContextLogsResponseBody) GetLogs() []*LogInfo {
	return s.Logs
}

func (s *GetPodContextLogsResponseBody) GetPodId() *string {
	return s.PodId
}

func (s *GetPodContextLogsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetPodContextLogsResponseBody) SetJobId(v string) *GetPodContextLogsResponseBody {
	s.JobId = &v
	return s
}

func (s *GetPodContextLogsResponseBody) SetLogs(v []*LogInfo) *GetPodContextLogsResponseBody {
	s.Logs = v
	return s
}

func (s *GetPodContextLogsResponseBody) SetPodId(v string) *GetPodContextLogsResponseBody {
	s.PodId = &v
	return s
}

func (s *GetPodContextLogsResponseBody) SetRequestId(v string) *GetPodContextLogsResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetPodContextLogsResponseBody) Validate() error {
	if s.Logs != nil {
		for _, item := range s.Logs {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
