// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetBdrcAgentServiceResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *GetBdrcAgentServiceResponseBodyData) *GetBdrcAgentServiceResponseBody
	GetData() *GetBdrcAgentServiceResponseBodyData
	SetRequestId(v string) *GetBdrcAgentServiceResponseBody
	GetRequestId() *string
}

type GetBdrcAgentServiceResponseBody struct {
	// The activation information of the Agent service.
	Data *GetBdrcAgentServiceResponseBodyData `json:"Data,omitempty" xml:"Data,omitempty" type:"Struct"`
	// The unique ID of the request.
	//
	// example:
	//
	// 700683DE-***-7DF9
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s GetBdrcAgentServiceResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetBdrcAgentServiceResponseBody) GoString() string {
	return s.String()
}

func (s *GetBdrcAgentServiceResponseBody) GetData() *GetBdrcAgentServiceResponseBodyData {
	return s.Data
}

func (s *GetBdrcAgentServiceResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetBdrcAgentServiceResponseBody) SetData(v *GetBdrcAgentServiceResponseBodyData) *GetBdrcAgentServiceResponseBody {
	s.Data = v
	return s
}

func (s *GetBdrcAgentServiceResponseBody) SetRequestId(v string) *GetBdrcAgentServiceResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetBdrcAgentServiceResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetBdrcAgentServiceResponseBodyData struct {
	// The activation time of the service. The value is a UNIX timestamp in seconds.
	//
	// example:
	//
	// 1764835200
	OpenTime *int64 `json:"OpenTime,omitempty" xml:"OpenTime,omitempty"`
	// The activation status of the service. Valid values:
	//
	// - NOT_OPEN: Not activated.
	//
	// - OPENED: Activated.
	//
	// - CEASED: Suspending.
	//
	// - CLOSED: Closed.
	//
	// example:
	//
	// OPENED
	ServiceStatus *string `json:"ServiceStatus,omitempty" xml:"ServiceStatus,omitempty"`
}

func (s GetBdrcAgentServiceResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetBdrcAgentServiceResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetBdrcAgentServiceResponseBodyData) GetOpenTime() *int64 {
	return s.OpenTime
}

func (s *GetBdrcAgentServiceResponseBodyData) GetServiceStatus() *string {
	return s.ServiceStatus
}

func (s *GetBdrcAgentServiceResponseBodyData) SetOpenTime(v int64) *GetBdrcAgentServiceResponseBodyData {
	s.OpenTime = &v
	return s
}

func (s *GetBdrcAgentServiceResponseBodyData) SetServiceStatus(v string) *GetBdrcAgentServiceResponseBodyData {
	s.ServiceStatus = &v
	return s
}

func (s *GetBdrcAgentServiceResponseBodyData) Validate() error {
	return dara.Validate(s)
}
