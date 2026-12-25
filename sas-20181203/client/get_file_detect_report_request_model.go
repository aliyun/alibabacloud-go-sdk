// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetFileDetectReportRequest interface {
	dara.Model
	String() string
	GoString() string
	SetEventId(v int64) *GetFileDetectReportRequest
	GetEventId() *int64
	SetField(v string) *GetFileDetectReportRequest
	GetField() *string
	SetFileHash(v string) *GetFileDetectReportRequest
	GetFileHash() *string
	SetLang(v string) *GetFileDetectReportRequest
	GetLang() *string
	SetResourceDirectoryAccountId(v int64) *GetFileDetectReportRequest
	GetResourceDirectoryAccountId() *int64
	SetSourceType(v string) *GetFileDetectReportRequest
	GetSourceType() *string
}

type GetFileDetectReportRequest struct {
	// The ID of the event associated with the detected file. You must specify at least one of the EventId and FileHash parameters.
	//
	// example:
	//
	// 81****
	EventId *int64 `json:"EventId,omitempty" xml:"EventId,omitempty"`
	// The fields to query. You can specify multiple values separated by commas.
	//
	// Valid values:
	//
	// - **ThreatTypes**: the type of the threat intelligence event.
	//
	// - **Intelligences**: the threat intelligence event.
	//
	// - **ThreatLevel**: the threat intelligence level.
	//
	// - **Basic**: the basic information of the report, such as the scan result.
	//
	// - **Sandbox**: the detailed detection report of the cloud sandbox.
	//
	// Note: The preceding values may not be accepted when SourceType is set to object_scan. Verify the available values by calling the operation without the Field parameter, or contact the product team to confirm the valid values.
	//
	// example:
	//
	// Basic,ThreatTypes,Intelligences,Sandbox
	Field *string `json:"Field,omitempty" xml:"Field,omitempty"`
	// The hash value of the file to be detected. You must specify at least one of the EventId and FileHash parameters.
	//
	// example:
	//
	// b63917332950e5d219d0737ffe31****
	FileHash *string `json:"FileHash,omitempty" xml:"FileHash,omitempty"`
	// The language of the request and response. Valid values:
	//
	// - **zh**: Chinese
	//
	// - **en**: English
	//
	// example:
	//
	// en
	Lang                       *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	ResourceDirectoryAccountId *int64  `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The type of the data source. Valid values:
	//
	// - **machine**: alerts for hosts.
	//
	// - **object_scan**: alerts for file detection.
	//
	// example:
	//
	// object_scan
	SourceType *string `json:"SourceType,omitempty" xml:"SourceType,omitempty"`
}

func (s GetFileDetectReportRequest) String() string {
	return dara.Prettify(s)
}

func (s GetFileDetectReportRequest) GoString() string {
	return s.String()
}

func (s *GetFileDetectReportRequest) GetEventId() *int64 {
	return s.EventId
}

func (s *GetFileDetectReportRequest) GetField() *string {
	return s.Field
}

func (s *GetFileDetectReportRequest) GetFileHash() *string {
	return s.FileHash
}

func (s *GetFileDetectReportRequest) GetLang() *string {
	return s.Lang
}

func (s *GetFileDetectReportRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *GetFileDetectReportRequest) GetSourceType() *string {
	return s.SourceType
}

func (s *GetFileDetectReportRequest) SetEventId(v int64) *GetFileDetectReportRequest {
	s.EventId = &v
	return s
}

func (s *GetFileDetectReportRequest) SetField(v string) *GetFileDetectReportRequest {
	s.Field = &v
	return s
}

func (s *GetFileDetectReportRequest) SetFileHash(v string) *GetFileDetectReportRequest {
	s.FileHash = &v
	return s
}

func (s *GetFileDetectReportRequest) SetLang(v string) *GetFileDetectReportRequest {
	s.Lang = &v
	return s
}

func (s *GetFileDetectReportRequest) SetResourceDirectoryAccountId(v int64) *GetFileDetectReportRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *GetFileDetectReportRequest) SetSourceType(v string) *GetFileDetectReportRequest {
	s.SourceType = &v
	return s
}

func (s *GetFileDetectReportRequest) Validate() error {
	return dara.Validate(s)
}
