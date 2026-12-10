// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGenerateSQLCatalogProfilesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *GenerateSQLCatalogProfilesResponseBody
	GetRequestId() *string
	SetTasks(v []*GenerateSQLCatalogProfilesResponseBodyTasks) *GenerateSQLCatalogProfilesResponseBody
	GetTasks() []*GenerateSQLCatalogProfilesResponseBodyTasks
}

type GenerateSQLCatalogProfilesResponseBody struct {
	// The request ID, which is used for troubleshooting. This is not an asynchronous task ID.
	//
	// example:
	//
	// 00000000-0000-0000-0000-000000000000
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The asynchronous profile tasks for each template.
	//
	// example:
	//
	// [{"TemplateId":"t2_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","TaskId":"00000000-0000-0000-0000-000000000001","Status":"READY"}]
	Tasks []*GenerateSQLCatalogProfilesResponseBodyTasks `json:"Tasks,omitempty" xml:"Tasks,omitempty" type:"Repeated"`
}

func (s GenerateSQLCatalogProfilesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GenerateSQLCatalogProfilesResponseBody) GoString() string {
	return s.String()
}

func (s *GenerateSQLCatalogProfilesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GenerateSQLCatalogProfilesResponseBody) GetTasks() []*GenerateSQLCatalogProfilesResponseBodyTasks {
	return s.Tasks
}

func (s *GenerateSQLCatalogProfilesResponseBody) SetRequestId(v string) *GenerateSQLCatalogProfilesResponseBody {
	s.RequestId = &v
	return s
}

func (s *GenerateSQLCatalogProfilesResponseBody) SetTasks(v []*GenerateSQLCatalogProfilesResponseBodyTasks) *GenerateSQLCatalogProfilesResponseBody {
	s.Tasks = v
	return s
}

func (s *GenerateSQLCatalogProfilesResponseBody) Validate() error {
	if s.Tasks != nil {
		for _, item := range s.Tasks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GenerateSQLCatalogProfilesResponseBodyTasks struct {
	// The status of the current object. For a profile task, READY indicates that the task is complete, and PENDING or PROCESSING indicates that the task is accepted or in progress. To check the data progress status, you must also refer to CompleteThrough.
	//
	// example:
	//
	// READY
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The asynchronous task identifier. For switch tasks, use DescribeTaskInfo to query the task. For profile tasks, retrieve the status by reading ProfileStatus and ProfileTaskId in the template details.
	//
	// example:
	//
	// 00000000-0000-0000-0000-000000000001
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The SQL template identifier. The format is t2_ followed by 64 lowercase hexadecimal characters. It is obtained from the template list of the current instance.
	//
	// example:
	//
	// t2_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s GenerateSQLCatalogProfilesResponseBodyTasks) String() string {
	return dara.Prettify(s)
}

func (s GenerateSQLCatalogProfilesResponseBodyTasks) GoString() string {
	return s.String()
}

func (s *GenerateSQLCatalogProfilesResponseBodyTasks) GetStatus() *string {
	return s.Status
}

func (s *GenerateSQLCatalogProfilesResponseBodyTasks) GetTaskId() *string {
	return s.TaskId
}

func (s *GenerateSQLCatalogProfilesResponseBodyTasks) GetTemplateId() *string {
	return s.TemplateId
}

func (s *GenerateSQLCatalogProfilesResponseBodyTasks) SetStatus(v string) *GenerateSQLCatalogProfilesResponseBodyTasks {
	s.Status = &v
	return s
}

func (s *GenerateSQLCatalogProfilesResponseBodyTasks) SetTaskId(v string) *GenerateSQLCatalogProfilesResponseBodyTasks {
	s.TaskId = &v
	return s
}

func (s *GenerateSQLCatalogProfilesResponseBodyTasks) SetTemplateId(v string) *GenerateSQLCatalogProfilesResponseBodyTasks {
	s.TemplateId = &v
	return s
}

func (s *GenerateSQLCatalogProfilesResponseBodyTasks) Validate() error {
	return dara.Validate(s)
}
