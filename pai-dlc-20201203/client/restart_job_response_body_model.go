// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRestartJobResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetJobId(v string) *RestartJobResponseBody
	GetJobId() *string
	SetRequestId(v string) *RestartJobResponseBody
	GetRequestId() *string
}

type RestartJobResponseBody struct {
	// The job ID.
	//
	// example:
	//
	// dlc-20210126170216-mtl37ge7gkvdz
	JobId *string `json:"JobId,omitempty" xml:"JobId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 473469C7-AA6F-4DC5-B3DB-A3DC0DE3C83E
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s RestartJobResponseBody) String() string {
	return dara.Prettify(s)
}

func (s RestartJobResponseBody) GoString() string {
	return s.String()
}

func (s *RestartJobResponseBody) GetJobId() *string {
	return s.JobId
}

func (s *RestartJobResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *RestartJobResponseBody) SetJobId(v string) *RestartJobResponseBody {
	s.JobId = &v
	return s
}

func (s *RestartJobResponseBody) SetRequestId(v string) *RestartJobResponseBody {
	s.RequestId = &v
	return s
}

func (s *RestartJobResponseBody) Validate() error {
	return dara.Validate(s)
}
