// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSiteMonitorResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetData(v *UpdateSiteMonitorResponseBodyData) *UpdateSiteMonitorResponseBody
	GetData() *UpdateSiteMonitorResponseBodyData
	SetRequestId(v string) *UpdateSiteMonitorResponseBody
	GetRequestId() *string
}

type UpdateSiteMonitorResponseBody struct {
	// The update result of the site monitoring task.
	Data *UpdateSiteMonitorResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The ID of this update request, which can be used to locate request logs.
	//
	// example:
	//
	// 2E24A6C0-1038-49B6-97D2-1234567890AB
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateSiteMonitorResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateSiteMonitorResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateSiteMonitorResponseBody) GetData() *UpdateSiteMonitorResponseBodyData {
	return s.Data
}

func (s *UpdateSiteMonitorResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateSiteMonitorResponseBody) SetData(v *UpdateSiteMonitorResponseBodyData) *UpdateSiteMonitorResponseBody {
	s.Data = v
	return s
}

func (s *UpdateSiteMonitorResponseBody) SetRequestId(v string) *UpdateSiteMonitorResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateSiteMonitorResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateSiteMonitorResponseBodyData struct {
	// The number of site monitoring tasks successfully updated by this request.
	//
	// example:
	//
	// 1
	Count *int32 `json:"count,omitempty" xml:"count,omitempty"`
}

func (s UpdateSiteMonitorResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s UpdateSiteMonitorResponseBodyData) GoString() string {
	return s.String()
}

func (s *UpdateSiteMonitorResponseBodyData) GetCount() *int32 {
	return s.Count
}

func (s *UpdateSiteMonitorResponseBodyData) SetCount(v int32) *UpdateSiteMonitorResponseBodyData {
	s.Count = &v
	return s
}

func (s *UpdateSiteMonitorResponseBodyData) Validate() error {
	return dara.Validate(s)
}
