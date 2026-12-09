// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeAttackAnalysisDataRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBase64(v string) *DescribeAttackAnalysisDataRequest
	GetBase64() *string
	SetCurrentPage(v int32) *DescribeAttackAnalysisDataRequest
	GetCurrentPage() *int32
	SetData(v string) *DescribeAttackAnalysisDataRequest
	GetData() *string
	SetEndTime(v int64) *DescribeAttackAnalysisDataRequest
	GetEndTime() *int64
	SetLang(v string) *DescribeAttackAnalysisDataRequest
	GetLang() *string
	SetPageSize(v int32) *DescribeAttackAnalysisDataRequest
	GetPageSize() *int32
	SetStartTime(v int64) *DescribeAttackAnalysisDataRequest
	GetStartTime() *int64
	SetType(v string) *DescribeAttackAnalysisDataRequest
	GetType() *string
}

type DescribeAttackAnalysisDataRequest struct {
	// Specifies whether to perform Base64 encoding on **client_url*	- in the query results. Valid values:
	//
	// - **true**: yes
	//
	// - **false**: no
	//
	// example:
	//
	// true
	Base64 *string `json:"Base64,omitempty" xml:"Base64,omitempty"`
	// The number of the page to return. Pages start from **1**.
	//
	// > If you set Type to **DETAILS**, this parameter is required.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// The filter conditions for attack events.
	//
	// > Description of the crack_type field:
	//
	// > - 3: MySQL brute-force attacks
	//
	// > - 4: FTP brute-force attacks
	//
	// > - 5: SSH brute-force attacks
	//
	// > - 6: RDP brute-force attacks
	//
	// > - 9: SQL Server brute-force attacks
	//
	// > - 101: Java Struts2 attack interception
	//
	// > - 102: Redis attack interception
	//
	// > - 103: AntSword WebShell communication
	//
	// > - 104: China Chopper WebShell communication
	//
	// > - 133: XISE WebShell communication
	//
	// > - sqli: SQL injection
	//
	// > - codei: code execution
	//
	// > - xss: XSS attack
	//
	// > - lfi: local file inclusion (LFI)
	//
	// > - rfi: remote file inclusion (RFI)
	//
	// > - webshell: web shell
	//
	// > - upload: upload vulnerability
	//
	// > - path: directory traversal
	//
	// > - bypass: unauthorized access
	//
	// > - csrf: CSRF
	//
	// > - crlf: CRLF
	//
	// > - other: other
	//
	// example:
	//
	// {"crack_type":"9"}
	Data *string `json:"Data,omitempty" xml:"Data,omitempty"`
	// The timestamp when the attack ended. Unit: seconds.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1649040221
	EndTime *int64 `json:"EndTime,omitempty" xml:"EndTime,omitempty"`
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
	// Settings for the paged query: the number of attack events to return on each paging page.
	//
	// > If you set Type to **DETAILS**, this parameter is required.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The timestamp when the attack started. By default, the data of the last 7 days is queried. Unit: seconds.
	//
	// > The start time can only be within the last 40 days.
	//
	// This parameter is required.
	//
	// example:
	//
	// 1644027670
	StartTime *int64 `json:"StartTime,omitempty" xml:"StartTime,omitempty"`
	// The details of the attack analysis. Valid values:
	//
	// - **TOTAL**: the number of attacks
	//
	// - **TREND**: the attack trend
	//
	// - **PIE_CHART**: Attack Type Distribution
	//
	// - **SOURCE_TOP**: the top 5 attack sources
	//
	// - **CLIENT_TOP**: the top 5 attacked assets
	//
	// - **DETAILS**: the list of attack details
	//
	// > If you set Type to **DETAILS**, the paging parameters are required.
	//
	// This parameter is required.
	//
	// example:
	//
	// DETAILS
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s DescribeAttackAnalysisDataRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribeAttackAnalysisDataRequest) GoString() string {
	return s.String()
}

func (s *DescribeAttackAnalysisDataRequest) GetBase64() *string {
	return s.Base64
}

func (s *DescribeAttackAnalysisDataRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribeAttackAnalysisDataRequest) GetData() *string {
	return s.Data
}

func (s *DescribeAttackAnalysisDataRequest) GetEndTime() *int64 {
	return s.EndTime
}

func (s *DescribeAttackAnalysisDataRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribeAttackAnalysisDataRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribeAttackAnalysisDataRequest) GetStartTime() *int64 {
	return s.StartTime
}

func (s *DescribeAttackAnalysisDataRequest) GetType() *string {
	return s.Type
}

func (s *DescribeAttackAnalysisDataRequest) SetBase64(v string) *DescribeAttackAnalysisDataRequest {
	s.Base64 = &v
	return s
}

func (s *DescribeAttackAnalysisDataRequest) SetCurrentPage(v int32) *DescribeAttackAnalysisDataRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribeAttackAnalysisDataRequest) SetData(v string) *DescribeAttackAnalysisDataRequest {
	s.Data = &v
	return s
}

func (s *DescribeAttackAnalysisDataRequest) SetEndTime(v int64) *DescribeAttackAnalysisDataRequest {
	s.EndTime = &v
	return s
}

func (s *DescribeAttackAnalysisDataRequest) SetLang(v string) *DescribeAttackAnalysisDataRequest {
	s.Lang = &v
	return s
}

func (s *DescribeAttackAnalysisDataRequest) SetPageSize(v int32) *DescribeAttackAnalysisDataRequest {
	s.PageSize = &v
	return s
}

func (s *DescribeAttackAnalysisDataRequest) SetStartTime(v int64) *DescribeAttackAnalysisDataRequest {
	s.StartTime = &v
	return s
}

func (s *DescribeAttackAnalysisDataRequest) SetType(v string) *DescribeAttackAnalysisDataRequest {
	s.Type = &v
	return s
}

func (s *DescribeAttackAnalysisDataRequest) Validate() error {
	return dara.Validate(s)
}
