// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribePropertyScaDetailRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBiz(v string) *DescribePropertyScaDetailRequest
	GetBiz() *string
	SetBizType(v string) *DescribePropertyScaDetailRequest
	GetBizType() *string
	SetCurrentPage(v int32) *DescribePropertyScaDetailRequest
	GetCurrentPage() *int32
	SetLang(v string) *DescribePropertyScaDetailRequest
	GetLang() *string
	SetName(v int64) *DescribePropertyScaDetailRequest
	GetName() *int64
	SetNextToken(v string) *DescribePropertyScaDetailRequest
	GetNextToken() *string
	SetPageSize(v int32) *DescribePropertyScaDetailRequest
	GetPageSize() *int32
	SetPid(v string) *DescribePropertyScaDetailRequest
	GetPid() *string
	SetPort(v string) *DescribePropertyScaDetailRequest
	GetPort() *string
	SetProcessStartedEnd(v int64) *DescribePropertyScaDetailRequest
	GetProcessStartedEnd() *int64
	SetProcessStartedStart(v int64) *DescribePropertyScaDetailRequest
	GetProcessStartedStart() *int64
	SetRemark(v string) *DescribePropertyScaDetailRequest
	GetRemark() *string
	SetResourceDirectoryAccountId(v int64) *DescribePropertyScaDetailRequest
	GetResourceDirectoryAccountId() *int64
	SetScaName(v string) *DescribePropertyScaDetailRequest
	GetScaName() *string
	SetScaNamePattern(v string) *DescribePropertyScaDetailRequest
	GetScaNamePattern() *string
	SetScaVersion(v string) *DescribePropertyScaDetailRequest
	GetScaVersion() *string
	SetSearchCriteriaList(v []*DescribePropertyScaDetailRequestSearchCriteriaList) *DescribePropertyScaDetailRequest
	GetSearchCriteriaList() []*DescribePropertyScaDetailRequestSearchCriteriaList
	SetSearchInfo(v string) *DescribePropertyScaDetailRequest
	GetSearchInfo() *string
	SetSearchInfoSub(v string) *DescribePropertyScaDetailRequest
	GetSearchInfoSub() *string
	SetSearchItem(v string) *DescribePropertyScaDetailRequest
	GetSearchItem() *string
	SetSearchItemSub(v string) *DescribePropertyScaDetailRequest
	GetSearchItemSub() *string
	SetUseNextToken(v bool) *DescribePropertyScaDetailRequest
	GetUseNextToken() *bool
	SetUser(v string) *DescribePropertyScaDetailRequest
	GetUser() *string
	SetUuid(v string) *DescribePropertyScaDetailRequest
	GetUuid() *string
}

type DescribePropertyScaDetailRequest struct {
	// Specifies the type of asset fingerprint to query. Default value: **sca**. Valid values:
	//
	// - **sca**: Middleware.
	//
	// - **sca_database**: Database.
	//
	// - **sca_web**: Web service.
	//
	// > If you do not specify this parameter, the default value **sca*	- is used, which indicates that middleware asset fingerprints are queried.
	//
	// example:
	//
	// sca
	Biz *string `json:"Biz,omitempty" xml:"Biz,omitempty"`
	// Specifies the type of the middleware, database, or web service to query. Valid values:
	//
	// - **system_service**: System service.
	//
	// - **software_library**: Software library.
	//
	// - **docker_component**: Docker component.
	//
	// - **database**: Database.
	//
	// - **web_container**: Web container.
	//
	// - **jar**: JAR package.
	//
	// - **web_framework**: Web framework.
	//
	// example:
	//
	// system_service
	BizType *string `json:"BizType,omitempty" xml:"BizType,omitempty"`
	// Specifies the page number of the returned results to display. Default value: **1**, which indicates that the first page is displayed.
	//
	// example:
	//
	// 1
	CurrentPage *int32 `json:"CurrentPage,omitempty" xml:"CurrentPage,omitempty"`
	// Specifies the language type for requests and responses. Default value: **zh**. Valid values:
	//
	// - **zh**: Chinese.
	//
	// - **en**: English.
	//
	// example:
	//
	// zh
	Lang *string `json:"Lang,omitempty" xml:"Lang,omitempty"`
	// Deprecated
	//
	// The name of the middleware, database, or web service.
	//
	// > This parameter is deprecated. Ignore this parameter.
	//
	// example:
	//
	// 1
	Name *int64 `json:"Name,omitempty" xml:"Name,omitempty"`
	// The token that marks the position from which to start reading. If you leave this parameter empty, the reading starts from the beginning.
	//
	// > You do not need to specify this parameter for the first call. The response to the first call includes the NextToken for the second call. The response to each subsequent call includes the NextToken for the next call.
	//
	// example:
	//
	// AAAAAV3MpHK1AP0pfERHZN5pu6k+AtdhNE3kgQEK36GujZ5on+tWdc+4WoaoMP/kUNxxxx
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The number of asset fingerprint entries to return on each page in a paging query. Default value: **10**, which indicates that 10 asset fingerprint entries are returned on each page.
	//
	// > Do not leave PageSize empty.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The process ID.
	//
	// example:
	//
	// 756
	Pid *string `json:"Pid,omitempty" xml:"Pid,omitempty"`
	// The listening port of the process.
	//
	// example:
	//
	// 68
	Port *string `json:"Port,omitempty" xml:"Port,omitempty"`
	// The end time of the timestamp query for process startup, in seconds.
	//
	// example:
	//
	// 1641110965
	ProcessStartedEnd *int64 `json:"ProcessStartedEnd,omitempty" xml:"ProcessStartedEnd,omitempty"`
	// The start time of the timestamp query for process startup, in seconds.
	//
	// example:
	//
	// 1641024565
	ProcessStartedStart *int64 `json:"ProcessStartedStart,omitempty" xml:"ProcessStartedStart,omitempty"`
	// The search condition, which is the server name or IP address.
	//
	// > Fuzzy search is supported.
	//
	// example:
	//
	// 192.168
	Remark *string `json:"Remark,omitempty" xml:"Remark,omitempty"`
	// The ID of the Alibaba Cloud account of the member accounts in the resource folder.
	//
	// > You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 1234567890123456
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// The name of the asset fingerprint to query.
	//
	// example:
	//
	// openssl
	ScaName *string `json:"ScaName,omitempty" xml:"ScaName,omitempty"`
	// The process name.
	//
	// example:
	//
	// open
	ScaNamePattern *string `json:"ScaNamePattern,omitempty" xml:"ScaNamePattern,omitempty"`
	// The version of the middleware, database, or web service.
	//
	// example:
	//
	// 1.0.2k
	ScaVersion *string `json:"ScaVersion,omitempty" xml:"ScaVersion,omitempty"`
	// The search condition list.
	SearchCriteriaList []*DescribePropertyScaDetailRequestSearchCriteriaList `json:"SearchCriteriaList,omitempty" xml:"SearchCriteriaList,omitempty" type:"Repeated"`
	// Specifies the content to query. You must enter different query content based on the value of **SearchItem**:
	//
	// - If **SearchItem*	- is set to **name**, you must enter the name of the asset fingerprint.
	//
	// - If **SearchItem*	- is set to **type**, you must select the type of the asset fingerprint to query. Valid values:
	//
	//     - **system_service**: System service.
	//
	//     - **software_library**: Software library.
	//
	//     - **docker_component**: Docker component.
	//
	//     - **database**: Database.
	//
	//     - **web_container**: Web container.
	//
	//     - **jar**: JAR package.
	//
	//     - **web_framework**: Web framework.
	//
	// > You must use **SearchItem*	- and **SearchInfo*	- together. By specifying both parameters (specifying only one is invalid), you can view all data of asset fingerprints with a specific name or type.
	//
	// example:
	//
	// openssl
	SearchInfo *string `json:"SearchInfo,omitempty" xml:"SearchInfo,omitempty"`
	// Specifies the content of the sub-search condition. You must enter different query content based on the value of **SearchItemSub**:
	//
	// - If **SearchItemSub*	- is set to **port**, you must enter the port.
	//
	// - If **SearchItemSub*	- is set to **pid**, you must enter the process ID.
	//
	// - If **SearchItemSub*	- is set to **version**, you must enter the version of the middleware, database, or web service.
	//
	// - If **SearchItemSub*	- is set to **user**, you must enter the username.
	//
	// > Sub-search conditions help you search for specific data lists of middleware, databases, or web services.
	//
	// example:
	//
	// 1.0.2k
	SearchInfoSub *string `json:"SearchInfoSub,omitempty" xml:"SearchInfoSub,omitempty"`
	// Specifies the type of the search condition. Valid values:
	//
	// - **name**: The name of the middleware, database, or web service.
	//
	// - **type**: The type of the middleware, database, or web service.
	//
	// > You must use **SearchItem*	- and **SearchInfo*	- together. By specifying both parameters (specifying only one is invalid), you can view all data of asset fingerprints with a specific name or type.
	//
	// example:
	//
	// name
	SearchItem *string `json:"SearchItem,omitempty" xml:"SearchItem,omitempty"`
	// Specifies the type of the sub-search condition. Valid values:
	//
	// - **port**: Port.
	//
	// - **pid**: Process ID.
	//
	// - **version**: Version.
	//
	// - **user**: User.
	//
	// example:
	//
	// version
	SearchItemSub *string `json:"SearchItemSub,omitempty" xml:"SearchItemSub,omitempty"`
	// Specifies whether to use the NextToken method to pull asset list data. If you use this parameter, TotalCount is not returned. Valid values:
	//
	// - **true**: Use the NextToken method.
	//
	// - **false**: Do not use the NextToken method.
	//
	// example:
	//
	// true
	UseNextToken *bool `json:"UseNextToken,omitempty" xml:"UseNextToken,omitempty"`
	// The user that runs the process.
	//
	// example:
	//
	// root
	User *string `json:"User,omitempty" xml:"User,omitempty"`
	// The UUID of the server where the middleware, database, or web service resides.
	//
	// example:
	//
	// uuid-02ebabe7-1c19-ab****
	Uuid *string `json:"Uuid,omitempty" xml:"Uuid,omitempty"`
}

func (s DescribePropertyScaDetailRequest) String() string {
	return dara.Prettify(s)
}

func (s DescribePropertyScaDetailRequest) GoString() string {
	return s.String()
}

func (s *DescribePropertyScaDetailRequest) GetBiz() *string {
	return s.Biz
}

func (s *DescribePropertyScaDetailRequest) GetBizType() *string {
	return s.BizType
}

func (s *DescribePropertyScaDetailRequest) GetCurrentPage() *int32 {
	return s.CurrentPage
}

func (s *DescribePropertyScaDetailRequest) GetLang() *string {
	return s.Lang
}

func (s *DescribePropertyScaDetailRequest) GetName() *int64 {
	return s.Name
}

func (s *DescribePropertyScaDetailRequest) GetNextToken() *string {
	return s.NextToken
}

func (s *DescribePropertyScaDetailRequest) GetPageSize() *int32 {
	return s.PageSize
}

func (s *DescribePropertyScaDetailRequest) GetPid() *string {
	return s.Pid
}

func (s *DescribePropertyScaDetailRequest) GetPort() *string {
	return s.Port
}

func (s *DescribePropertyScaDetailRequest) GetProcessStartedEnd() *int64 {
	return s.ProcessStartedEnd
}

func (s *DescribePropertyScaDetailRequest) GetProcessStartedStart() *int64 {
	return s.ProcessStartedStart
}

func (s *DescribePropertyScaDetailRequest) GetRemark() *string {
	return s.Remark
}

func (s *DescribePropertyScaDetailRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *DescribePropertyScaDetailRequest) GetScaName() *string {
	return s.ScaName
}

func (s *DescribePropertyScaDetailRequest) GetScaNamePattern() *string {
	return s.ScaNamePattern
}

func (s *DescribePropertyScaDetailRequest) GetScaVersion() *string {
	return s.ScaVersion
}

func (s *DescribePropertyScaDetailRequest) GetSearchCriteriaList() []*DescribePropertyScaDetailRequestSearchCriteriaList {
	return s.SearchCriteriaList
}

func (s *DescribePropertyScaDetailRequest) GetSearchInfo() *string {
	return s.SearchInfo
}

func (s *DescribePropertyScaDetailRequest) GetSearchInfoSub() *string {
	return s.SearchInfoSub
}

func (s *DescribePropertyScaDetailRequest) GetSearchItem() *string {
	return s.SearchItem
}

func (s *DescribePropertyScaDetailRequest) GetSearchItemSub() *string {
	return s.SearchItemSub
}

func (s *DescribePropertyScaDetailRequest) GetUseNextToken() *bool {
	return s.UseNextToken
}

func (s *DescribePropertyScaDetailRequest) GetUser() *string {
	return s.User
}

func (s *DescribePropertyScaDetailRequest) GetUuid() *string {
	return s.Uuid
}

func (s *DescribePropertyScaDetailRequest) SetBiz(v string) *DescribePropertyScaDetailRequest {
	s.Biz = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetBizType(v string) *DescribePropertyScaDetailRequest {
	s.BizType = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetCurrentPage(v int32) *DescribePropertyScaDetailRequest {
	s.CurrentPage = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetLang(v string) *DescribePropertyScaDetailRequest {
	s.Lang = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetName(v int64) *DescribePropertyScaDetailRequest {
	s.Name = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetNextToken(v string) *DescribePropertyScaDetailRequest {
	s.NextToken = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetPageSize(v int32) *DescribePropertyScaDetailRequest {
	s.PageSize = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetPid(v string) *DescribePropertyScaDetailRequest {
	s.Pid = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetPort(v string) *DescribePropertyScaDetailRequest {
	s.Port = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetProcessStartedEnd(v int64) *DescribePropertyScaDetailRequest {
	s.ProcessStartedEnd = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetProcessStartedStart(v int64) *DescribePropertyScaDetailRequest {
	s.ProcessStartedStart = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetRemark(v string) *DescribePropertyScaDetailRequest {
	s.Remark = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetResourceDirectoryAccountId(v int64) *DescribePropertyScaDetailRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetScaName(v string) *DescribePropertyScaDetailRequest {
	s.ScaName = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetScaNamePattern(v string) *DescribePropertyScaDetailRequest {
	s.ScaNamePattern = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetScaVersion(v string) *DescribePropertyScaDetailRequest {
	s.ScaVersion = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetSearchCriteriaList(v []*DescribePropertyScaDetailRequestSearchCriteriaList) *DescribePropertyScaDetailRequest {
	s.SearchCriteriaList = v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetSearchInfo(v string) *DescribePropertyScaDetailRequest {
	s.SearchInfo = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetSearchInfoSub(v string) *DescribePropertyScaDetailRequest {
	s.SearchInfoSub = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetSearchItem(v string) *DescribePropertyScaDetailRequest {
	s.SearchItem = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetSearchItemSub(v string) *DescribePropertyScaDetailRequest {
	s.SearchItemSub = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetUseNextToken(v bool) *DescribePropertyScaDetailRequest {
	s.UseNextToken = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetUser(v string) *DescribePropertyScaDetailRequest {
	s.User = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) SetUuid(v string) *DescribePropertyScaDetailRequest {
	s.Uuid = &v
	return s
}

func (s *DescribePropertyScaDetailRequest) Validate() error {
	if s.SearchCriteriaList != nil {
		for _, item := range s.SearchCriteriaList {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribePropertyScaDetailRequestSearchCriteriaList struct {
	// The name of the search condition.
	//
	// example:
	//
	// Name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The filter value of the search condition.
	//
	// example:
	//
	// test
	Value *string `json:"Value,omitempty" xml:"Value,omitempty"`
}

func (s DescribePropertyScaDetailRequestSearchCriteriaList) String() string {
	return dara.Prettify(s)
}

func (s DescribePropertyScaDetailRequestSearchCriteriaList) GoString() string {
	return s.String()
}

func (s *DescribePropertyScaDetailRequestSearchCriteriaList) GetName() *string {
	return s.Name
}

func (s *DescribePropertyScaDetailRequestSearchCriteriaList) GetValue() *string {
	return s.Value
}

func (s *DescribePropertyScaDetailRequestSearchCriteriaList) SetName(v string) *DescribePropertyScaDetailRequestSearchCriteriaList {
	s.Name = &v
	return s
}

func (s *DescribePropertyScaDetailRequestSearchCriteriaList) SetValue(v string) *DescribePropertyScaDetailRequestSearchCriteriaList {
	s.Value = &v
	return s
}

func (s *DescribePropertyScaDetailRequestSearchCriteriaList) Validate() error {
	return dara.Validate(s)
}
