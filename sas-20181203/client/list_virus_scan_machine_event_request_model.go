// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListVirusScanMachineEventRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCurrentPage(v int32) *ListVirusScanMachineEventRequest
	GetCurrentPage() *int32
	SetLang(v string) *ListVirusScanMachineEventRequest
	GetLang() *string
	SetOperateTaskId(v string) *ListVirusScanMachineEventRequest
	GetOperateTaskId() *string
	SetPageSize(v int32) *ListVirusScanMachineEventRequest
	GetPageSize() *int32
	SetResourceDirectoryAccountId(v int64) *ListVirusScanMachineEventRequest
	GetResourceDirectoryAccountId() *int64
	SetUuid(v string) *ListVirusScanMachineEventRequest
	GetUuid() *string
}

type ListVirusScanMachineEventRequest struct {
	// The page number of the current page for paging in a paged query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The language of the request and response messages. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// The ID of the task generated when you handle alerts.
	//
	// > You can call the [OperateVirusEvents](~~OperateVirusEvents~~) operation to handle alerts and obtain this parameter.
	//
	// example:
	//
	// 233886xx
	OperateTaskId *string `json:"OperateTaskId,omitempty" xml:"OperateTaskId,omitempty"`
	// The maximum number of entries to return on each page for paging in a paged query.
	//
	// This parameter is required.
	//
	// example:
	//
	// 20
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The ID of the member accounts of the resource folder (Alibaba Cloud account).
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 127608589417****
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The UUID of the server.
	//
	// example:
	//
	// a6931624-c43e-4323-9128-a6be6ffdxxxx
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s ListVirusScanMachineEventRequest) String() string {
	return dara.Prettify(s)
}

func (s ListVirusScanMachineEventRequest) GoString() string {
	return s.String()
}

func (s *ListVirusScanMachineEventRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *ListVirusScanMachineEventRequest) GetLang() *string {
	return s.Lang
}

func (s *ListVirusScanMachineEventRequest) GetOperateTaskId() *string {
	return s.OperateTaskId
}

func (s *ListVirusScanMachineEventRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListVirusScanMachineEventRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *ListVirusScanMachineEventRequest) GetUuid() *string {
	return s.Uuid
}

func (s *ListVirusScanMachineEventRequest) SetCurrentPage(v int32) *ListVirusScanMachineEventRequest {
	s.CurrentPage = &v
	return s
}

func (s *ListVirusScanMachineEventRequest) SetLang(v string) *ListVirusScanMachineEventRequest {
	s.Lang = &v
	return s
}

func (s *ListVirusScanMachineEventRequest) SetOperateTaskId(v string) *ListVirusScanMachineEventRequest {
	s.OperateTaskId = &v
	return s
}

func (s *ListVirusScanMachineEventRequest) SetPageSize(v int32) *ListVirusScanMachineEventRequest {
	s.PageSize = &v
	return s
}

func (s *ListVirusScanMachineEventRequest) SetResourceDirectoryAccountId(v int64) *ListVirusScanMachineEventRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *ListVirusScanMachineEventRequest) SetUuid(v string) *ListVirusScanMachineEventRequest {
	s.Uuid = &v
	return s
}

func (s *ListVirusScanMachineEventRequest) Validate() error {
	return dara.Validate(s)
}
