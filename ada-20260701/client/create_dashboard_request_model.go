// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDashboardRequest interface {
	dara.Model
	String() string
	GoString() string
	SetCommitMessage(v string) *CreateDashboardRequest
	GetCommitMessage() *string
	SetDescription(v string) *CreateDashboardRequest
	GetDescription() *string
	SetFilterValues(v string) *CreateDashboardRequest
	GetFilterValues() *string
	SetName(v string) *CreateDashboardRequest
	GetName() *string
	SetSource(v string) *CreateDashboardRequest
	GetSource() *string
	SetSourceUploadId(v string) *CreateDashboardRequest
	GetSourceUploadId() *string
	SetTitle(v string) *CreateDashboardRequest
	GetTitle() *string
}

type CreateDashboardRequest struct {
	// The commit message for the initial version. It can be up to 1,024 characters in length.
	//
	// example:
	//
	// Initialize the revenue overview dashboard
	CommitMessage *string `json:"CommitMessage,omitempty" xml:"CommitMessage,omitempty"`
	// The description of the dashboard. It can be up to 2,000 characters in length.
	//
	// example:
	//
	// Displays the daily revenue and order trends of core channels
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The initially confirmed filter value mapping as a JSON object string, where the key is filterId. The size cannot exceed 2 MiB. If this parameter is not provided, the default filter values are used. If it has already been provided through the uploaded envelope, do not pass it again.
	//
	// example:
	//
	// {"region":"cn-hangzhou"}
	FilterValues *string `json:"FilterValues,omitempty" xml:"FilterValues,omitempty"`
	// The URL name of the dashboard, which must be unique within the current tenant. It supports only lowercase letters, digits, underscores (`_`), and hyphens (`-`), and must be 1 to 128 characters in length. If this parameter is not provided, the server-generated DashboardId is used by default.
	//
	// example:
	//
	// revenue-dashboard
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The inline dashboard author source JSON string. The size cannot exceed 2 MiB. You must specify either this parameter or SourceUploadId, but not both. For specific fields, refer to the supplementary description of request parameters.
	//
	// example:
	//
	// {"schemaVersion":2,"changeOrigin":"MANUAL","html":"<!doctype html><html><head><title>Dashboard</title><script src=\\"https://cdn.tailwindcss.com\\"></script></head><body><main data-ada-node-id=\\"root\\"><h1>Revenue overview dashboard</h1></main></body></html>","descriptor":{"metadata":{"timeZone":"Asia/Shanghai","viewMode":"snapshot"},"theme":{"themeId":"operating-ledger","themeVersion":1,"colorMode":"LIGHT"},"filters":[],"queries":[],"analysis":{"modules":[]},"insightSlots":[]}}
	Source *string `json:"Source,omitempty" xml:"Source,omitempty"`
	// The ID of the ticket obtained through CreateDashboardSourceUpload and used to complete the upload. You must specify either this parameter or Source, but not both. Repeated calls using the same ticket are idempotent and return the created dashboard.
	//
	// example:
	//
	// dsu_exampleUploadTicketPayload.0123456789abcdef0123456789abcdef0123456789a
	SourceUploadId *string `json:"SourceUploadId,omitempty" xml:"SourceUploadId,omitempty"`
	// The display title of the dashboard. It must be 1 to 128 characters in length and cannot contain only whitespace characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// Revenue overview dashboard
	Title *string `json:"Title,omitempty" xml:"Title,omitempty"`
}

func (s CreateDashboardRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateDashboardRequest) GoString() string {
	return s.String()
}

func (s *CreateDashboardRequest) GetCommitMessage() *string {
	return s.CommitMessage
}

func (s *CreateDashboardRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateDashboardRequest) GetFilterValues() *string {
	return s.FilterValues
}

func (s *CreateDashboardRequest) GetName() *string {
	return s.Name
}

func (s *CreateDashboardRequest) GetSource() *string {
	return s.Source
}

func (s *CreateDashboardRequest) GetSourceUploadId() *string {
	return s.SourceUploadId
}

func (s *CreateDashboardRequest) GetTitle() *string {
	return s.Title
}

func (s *CreateDashboardRequest) SetCommitMessage(v string) *CreateDashboardRequest {
	s.CommitMessage = &v
	return s
}

func (s *CreateDashboardRequest) SetDescription(v string) *CreateDashboardRequest {
	s.Description = &v
	return s
}

func (s *CreateDashboardRequest) SetFilterValues(v string) *CreateDashboardRequest {
	s.FilterValues = &v
	return s
}

func (s *CreateDashboardRequest) SetName(v string) *CreateDashboardRequest {
	s.Name = &v
	return s
}

func (s *CreateDashboardRequest) SetSource(v string) *CreateDashboardRequest {
	s.Source = &v
	return s
}

func (s *CreateDashboardRequest) SetSourceUploadId(v string) *CreateDashboardRequest {
	s.SourceUploadId = &v
	return s
}

func (s *CreateDashboardRequest) SetTitle(v string) *CreateDashboardRequest {
	s.Title = &v
	return s
}

func (s *CreateDashboardRequest) Validate() error {
	return dara.Validate(s)
}
