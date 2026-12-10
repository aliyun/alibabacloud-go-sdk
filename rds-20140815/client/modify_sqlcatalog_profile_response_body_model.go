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
	// The current version of the profile and user edits. When you modify the profile, set ExpectedProfileVersion to the most recently read version.
	//
	// example:
	//
	// 1
	ProfileVersion *int64 `json:"ProfileVersion,omitempty" xml:"ProfileVersion,omitempty"`
	// The request ID, used for troubleshooting. This is not an asynchronous task ID.
	//
	// example:
	//
	// 00000000-0000-0000-0000-000000000000
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The status of the current object. For a profile task, READY indicates that the task is complete, whereas PENDING or PROCESSING indicates that the task is accepted or being executed. For the data watermark status, you must check it together with CompleteThrough.
	//
	// example:
	//
	// READY
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The asynchronous task identifier. Use DescribeTaskInfo to query switch tasks. For profile tasks, read the result back by using ProfileStatus and ProfileTaskId in the template details.
	//
	// example:
	//
	// 00000000-0000-0000-0000-000000000001
	TaskId *string `json:"TaskId,omitempty" xml:"TaskId,omitempty"`
	// The SQL template identifier, in the format of t2_ followed by 64 lowercase hexadecimal characters. You can obtain this identifier from the template list of the current instance.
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
