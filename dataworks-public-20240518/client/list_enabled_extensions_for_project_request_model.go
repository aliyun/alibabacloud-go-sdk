// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListEnabledExtensionsForProjectRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEventCode(v string) *ListEnabledExtensionsForProjectRequest
	GetEventCode() *string
	SetFileType(v string) *ListEnabledExtensionsForProjectRequest
	GetFileType() *string
	SetProjectId(v int64) *ListEnabledExtensionsForProjectRequest
	GetProjectId() *int64
}

type ListEnabledExtensionsForProjectRequest struct {
	// The extension point event code. You can obtain it from Extension.BindEventList returned by GetExtension, or see [Extension point event codes](https://www.alibabacloud.com/help/en/dataworks/user-guide/formats-of-event-messages-sent-to-eventbridge).
	//
	// This parameter is required.
	//
	// example:
	//
	// commit-file
	EventCode *string `json:"EventCode,omitempty" xml:"EventCode,omitempty"`
	// The code type of the file, passed as a string. For example, pass 10 for an ODPS SQL node. If specified, the system filters the extensions based on the file type rules configured for the event. If not specified, file type filtering is skipped. For valid values, see [Node types](https://www.alibabacloud.com/help/en/dataworks/user-guide/dataworks-nodes).
	//
	// example:
	//
	// 10
	FileType *string `json:"FileType,omitempty" xml:"FileType,omitempty"`
	// The ID of the target workspace. The value must be a positive integer. You can view it in the workspace list in the DataWorks console.
	//
	// This parameter is required.
	//
	// example:
	//
	// 123456
	ProjectId *int64 `json:"ProjectId,omitempty" xml:"ProjectId,omitempty"`
}

func (s ListEnabledExtensionsForProjectRequest) String() string {
	return dara.Prettify(s)
}

func (s ListEnabledExtensionsForProjectRequest) GoString() string {
	return s.String()
}

func (s *ListEnabledExtensionsForProjectRequest) GetEventCode() *string {
	return s.EventCode
}

func (s *ListEnabledExtensionsForProjectRequest) GetFileType() *string {
	return s.FileType
}

func (s *ListEnabledExtensionsForProjectRequest) GetProjectId() *int64 {
	return s.ProjectId
}

func (s *ListEnabledExtensionsForProjectRequest) SetEventCode(v string) *ListEnabledExtensionsForProjectRequest {
	s.EventCode = &v
	return s
}

func (s *ListEnabledExtensionsForProjectRequest) SetFileType(v string) *ListEnabledExtensionsForProjectRequest {
	s.FileType = &v
	return s
}

func (s *ListEnabledExtensionsForProjectRequest) SetProjectId(v int64) *ListEnabledExtensionsForProjectRequest {
	s.ProjectId = &v
	return s
}

func (s *ListEnabledExtensionsForProjectRequest) Validate() error {
	return dara.Validate(s)
}
