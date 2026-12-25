// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSiteMonitorResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *CreateSiteMonitorResponseBody
	GetRequestId() *string
	SetTaskInfo(v *CreateSiteMonitorResponseBodyTaskInfo) *CreateSiteMonitorResponseBody
	GetTaskInfo() *CreateSiteMonitorResponseBodyTaskInfo
}

type CreateSiteMonitorResponseBody struct {
	// The request ID of the API call.
	//
	// example:
	//
	// 41E1B836-28DF-4732-9F2C-5A68BD11C204
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The information about the site monitoring task created in this request, including the task ID and task name.
	TaskInfo *CreateSiteMonitorResponseBodyTaskInfo `json:"taskInfo,omitempty" xml:"taskInfo,omitempty" type:"Struct"`
}

func (s CreateSiteMonitorResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateSiteMonitorResponseBody) GoString() string {
	return s.String()
}

func (s *CreateSiteMonitorResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateSiteMonitorResponseBody) GetTaskInfo() *CreateSiteMonitorResponseBodyTaskInfo {
	return s.TaskInfo
}

func (s *CreateSiteMonitorResponseBody) SetRequestId(v string) *CreateSiteMonitorResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateSiteMonitorResponseBody) SetTaskInfo(v *CreateSiteMonitorResponseBodyTaskInfo) *CreateSiteMonitorResponseBody {
	s.TaskInfo = v
	return s
}

func (s *CreateSiteMonitorResponseBody) Validate() error {
	if s.TaskInfo != nil {
		if err := s.TaskInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateSiteMonitorResponseBodyTaskInfo struct {
	// The ID of the site monitoring task created in this request.
	//
	// example:
	//
	// 249383d4-4e16-4c2b-85a7-5ab6d6cd70cb
	TaskId *string `json:"taskId,omitempty" xml:"taskId,omitempty"`
	// The name of the site monitoring task created in this request.
	//
	// example:
	//
	// homepage_probe
	TaskName *string `json:"taskName,omitempty" xml:"taskName,omitempty"`
}

func (s CreateSiteMonitorResponseBodyTaskInfo) String() string {
	return dara.Prettify(s)
}

func (s CreateSiteMonitorResponseBodyTaskInfo) GoString() string {
	return s.String()
}

func (s *CreateSiteMonitorResponseBodyTaskInfo) GetTaskId() *string {
	return s.TaskId
}

func (s *CreateSiteMonitorResponseBodyTaskInfo) GetTaskName() *string {
	return s.TaskName
}

func (s *CreateSiteMonitorResponseBodyTaskInfo) SetTaskId(v string) *CreateSiteMonitorResponseBodyTaskInfo {
	s.TaskId = &v
	return s
}

func (s *CreateSiteMonitorResponseBodyTaskInfo) SetTaskName(v string) *CreateSiteMonitorResponseBodyTaskInfo {
	s.TaskName = &v
	return s
}

func (s *CreateSiteMonitorResponseBodyTaskInfo) Validate() error {
	return dara.Validate(s)
}
