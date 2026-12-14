// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifySQLCatalogProfileResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetProfileVersion(v int64) *ModifySQLCatalogProfileResponseBody
	GetProfileVersion() *int64
	SetRequestId(v string) *ModifySQLCatalogProfileResponseBody
	GetRequestId() *string
	SetStatus(v string) *ModifySQLCatalogProfileResponseBody
	GetStatus() *string
	SetTaskId(v string) *ModifySQLCatalogProfileResponseBody
	GetTaskId() *string
	SetTemplateId(v string) *ModifySQLCatalogProfileResponseBody
	GetTemplateId() *string
}

type ModifySQLCatalogProfileResponseBody struct {
	// The current version of the profile and user edits. When modifying, use the recently read version as ExpectedProfileVersion.
	//
	// example:
	//
	// 1
	ProfileVersion *int64 `json:"ProfileVersion,omitempty" xml:"ProfileVersion,omitempty"`
	// The ID of the request, which is used for troubleshooting. This is not an asynchronous task ID.
	//
	// example:
	//
	// 00000000-0000-0000-0000-000000000000
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The status of the current object. For profile tasks, READY indicates completion, while PENDING or PROCESSING only indicates that the task is accepted or being executed. The data watermark status must be evaluated together with CompleteThrough.
	//
	// example:
	//
	// READY
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The ID of the asynchronous task. Use DescribeTaskInfo to query switch tasks. For profile tasks, read the status back through ProfileStatus and ProfileTaskId in the template details.
	//
	// example:
	//
	// 00000000-0000-0000-0000-000000000001
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The ID of the SQL template. The format is t2_ followed by 64 lowercase hexadecimal characters. You can obtain it from the template list of the current instance.
	//
	// example:
	//
	// t2_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
	TemplateId *string `json:"TemplateId,omitempty" xml:"TemplateId,omitempty"`
}

func (s ModifySQLCatalogProfileResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ModifySQLCatalogProfileResponseBody) GoString() string {
	return s.String()
}

func (s *ModifySQLCatalogProfileResponseBody) GetProfileVersion() *int64 {
	return s.ProfileVersion
}

func (s *ModifySQLCatalogProfileResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ModifySQLCatalogProfileResponseBody) GetStatus() *string {
	return s.Status
}

func (s *ModifySQLCatalogProfileResponseBody) GetTaskId() *string {
	return s.TaskId
}

func (s *ModifySQLCatalogProfileResponseBody) GetTemplateId() *string {
	return s.TemplateId
}

func (s *ModifySQLCatalogProfileResponseBody) SetProfileVersion(v int64) *ModifySQLCatalogProfileResponseBody {
	s.ProfileVersion = &v
	return s
}

func (s *ModifySQLCatalogProfileResponseBody) SetRequestId(v string) *ModifySQLCatalogProfileResponseBody {
	s.RequestId = &v
	return s
}

func (s *ModifySQLCatalogProfileResponseBody) SetStatus(v string) *ModifySQLCatalogProfileResponseBody {
	s.Status = &v
	return s
}

func (s *ModifySQLCatalogProfileResponseBody) SetTaskId(v string) *ModifySQLCatalogProfileResponseBody {
	s.TaskId = &v
	return s
}

func (s *ModifySQLCatalogProfileResponseBody) SetTemplateId(v string) *ModifySQLCatalogProfileResponseBody {
	s.TemplateId = &v
	return s
}

func (s *ModifySQLCatalogProfileResponseBody) Validate() error {
	return dara.Validate(s)
}
