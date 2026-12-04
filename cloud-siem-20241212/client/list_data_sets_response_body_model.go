// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDataSetsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetDataSets(v []*ListDataSetsResponseBodyDataSets) *ListDataSetsResponseBody
	GetDataSets() []*ListDataSetsResponseBodyDataSets
	SetMaxResults(v int32) *ListDataSetsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListDataSetsResponseBody
	GetNextToken() *string
	SetPageNumber(v int32) *ListDataSetsResponseBody
	GetPageNumber() *int32
	SetPageSize(v int32) *ListDataSetsResponseBody
	GetPageSize() *int32
	SetRequestId(v string) *ListDataSetsResponseBody
	GetRequestId() *string
	SetTotalCount(v int32) *ListDataSetsResponseBody
	GetTotalCount() *int32
}

type ListDataSetsResponseBody struct {
	// The list of data sets.
	DataSets []*ListDataSetsResponseBodyDataSets `json:"DataSets,omitempty" xml:"DataSets,omitempty" type:"Repeated"`
	// The maximum number of results returned for each query when the NextToken method is used. Value range: 1 to 100. Default value: 50.
	//
	// example:
	//
	// 50
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The token to start the next query.
	//
	// example:
	//
	// AAAAAUqcj6VO4E3ECWIrFczs****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The page number.
	//
	// example:
	//
	// 1
	PageNumber *int32 `json:"PageNumber,omitempty" xml:"PageNumber,omitempty"`
	// The number of entries per page.
	//
	// example:
	//
	// 10
	PageSize *int32 `json:"PageSize,omitempty" xml:"PageSize,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 157CFBB5-B56F-566F-8991-B3C51799****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The total number of entries.
	//
	// example:
	//
	// 57
	TotalCount *int32 `json:"TotalCount,omitempty" xml:"TotalCount,omitempty"`
}

func (s ListDataSetsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListDataSetsResponseBody) GoString() string {
	return s.String()
}

func (s *ListDataSetsResponseBody) GetDataSets() []*ListDataSetsResponseBodyDataSets {
	return s.DataSets
}

func (s *ListDataSetsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListDataSetsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListDataSetsResponseBody) GetPageNumber() *int32 {
	return s.PageNumber
}

func (s *ListDataSetsResponseBody) GetPageSize() *int32 {
	return s.PageSize
}

func (s *ListDataSetsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListDataSetsResponseBody) GetTotalCount() *int32 {
	return s.TotalCount
}

func (s *ListDataSetsResponseBody) SetDataSets(v []*ListDataSetsResponseBodyDataSets) *ListDataSetsResponseBody {
	s.DataSets = v
	return s
}

func (s *ListDataSetsResponseBody) SetMaxResults(v int32) *ListDataSetsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListDataSetsResponseBody) SetNextToken(v string) *ListDataSetsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListDataSetsResponseBody) SetPageNumber(v int32) *ListDataSetsResponseBody {
	s.PageNumber = &v
	return s
}

func (s *ListDataSetsResponseBody) SetPageSize(v int32) *ListDataSetsResponseBody {
	s.PageSize = &v
	return s
}

func (s *ListDataSetsResponseBody) SetRequestId(v string) *ListDataSetsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListDataSetsResponseBody) SetTotalCount(v int32) *ListDataSetsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListDataSetsResponseBody) Validate() error {
	if s.DataSets != nil {
		for _, item := range s.DataSets {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDataSetsResponseBodyDataSets struct {
	// The time when the data set was created. The value is a UNIX timestamp. Unit: milliseconds.
	//
	// example:
	//
	// 1713787368000
	CreateTime *int64 `json:"CreateTime,omitempty" xml:"CreateTime,omitempty"`
	// The description of the data set.
	//
	// example:
	//
	// lmftest desc
	DataSetDescription *string `json:"DataSetDescription,omitempty" xml:"DataSetDescription,omitempty"`
	// The unique key name of the data set.
	//
	// example:
	//
	// ip
	DataSetFieldKeyName *string `json:"DataSetFieldKeyName,omitempty" xml:"DataSetFieldKeyName,omitempty"`
	// The field names of the data set.
	//
	// example:
	//
	// ["ip","region"]
	DataSetFieldNames *string `json:"DataSetFieldNames,omitempty" xml:"DataSetFieldNames,omitempty"`
	// The name of the uploaded data set file.
	//
	// example:
	//
	// cloudsiem-dataset/1358117679873357_174338773****.csv
	DataSetFileName *string `json:"DataSetFileName,omitempty" xml:"DataSetFileName,omitempty"`
	// The data set ID.
	//
	// example:
	//
	// dataset-t8ha6p7k61rmniqw****
	DataSetId *string `json:"DataSetId,omitempty" xml:"DataSetId,omitempty"`
	// The data set name.
	//
	// example:
	//
	// lmftest
	DataSetName *string `json:"DataSetName,omitempty" xml:"DataSetName,omitempty"`
	// The references of the data set.
	DataSetReferences []*ListDataSetsResponseBodyDataSetsDataSetReferences `json:"DataSetReferences,omitempty" xml:"DataSetReferences,omitempty" type:"Repeated"`
	// The status of the data set. Valid values:
	//
	// - 0: Deleted.
	//
	// - 1: Enabled.
	//
	// example:
	//
	// 1
	DataSetStatus *int32 `json:"DataSetStatus,omitempty" xml:"DataSetStatus,omitempty"`
	// The type of the data set. Valid values:
	//
	// - custom: Custom.
	//
	// - preset: Preset.
	//
	// example:
	//
	// preset
	DataSetType *string `json:"DataSetType,omitempty" xml:"DataSetType,omitempty"`
	// The list of recognizers.
	IpWhitelistRecognizers []*ListDataSetsResponseBodyDataSetsIpWhitelistRecognizers `json:"IpWhitelistRecognizers,omitempty" xml:"IpWhitelistRecognizers,omitempty" type:"Repeated"`
	// The time when the data set was updated. The value is a UNIX timestamp. Unit: milliseconds.
	//
	// example:
	//
	// 1713787368000
	UpdateTime *int64 `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
}

func (s ListDataSetsResponseBodyDataSets) String() string {
	return dara.Prettify(s)
}

func (s ListDataSetsResponseBodyDataSets) GoString() string {
	return s.String()
}

func (s *ListDataSetsResponseBodyDataSets) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *ListDataSetsResponseBodyDataSets) GetDataSetDescription() *string {
	return s.DataSetDescription
}

func (s *ListDataSetsResponseBodyDataSets) GetDataSetFieldKeyName() *string {
	return s.DataSetFieldKeyName
}

func (s *ListDataSetsResponseBodyDataSets) GetDataSetFieldNames() *string {
	return s.DataSetFieldNames
}

func (s *ListDataSetsResponseBodyDataSets) GetDataSetFileName() *string {
	return s.DataSetFileName
}

func (s *ListDataSetsResponseBodyDataSets) GetDataSetId() *string {
	return s.DataSetId
}

func (s *ListDataSetsResponseBodyDataSets) GetDataSetName() *string {
	return s.DataSetName
}

func (s *ListDataSetsResponseBodyDataSets) GetDataSetReferences() []*ListDataSetsResponseBodyDataSetsDataSetReferences {
	return s.DataSetReferences
}

func (s *ListDataSetsResponseBodyDataSets) GetDataSetStatus() *int32 {
	return s.DataSetStatus
}

func (s *ListDataSetsResponseBodyDataSets) GetDataSetType() *string {
	return s.DataSetType
}

func (s *ListDataSetsResponseBodyDataSets) GetIpWhitelistRecognizers() []*ListDataSetsResponseBodyDataSetsIpWhitelistRecognizers {
	return s.IpWhitelistRecognizers
}

func (s *ListDataSetsResponseBodyDataSets) GetUpdateTime() *int64 {
	return s.UpdateTime
}

func (s *ListDataSetsResponseBodyDataSets) SetCreateTime(v int64) *ListDataSetsResponseBodyDataSets {
	s.CreateTime = &v
	return s
}

func (s *ListDataSetsResponseBodyDataSets) SetDataSetDescription(v string) *ListDataSetsResponseBodyDataSets {
	s.DataSetDescription = &v
	return s
}

func (s *ListDataSetsResponseBodyDataSets) SetDataSetFieldKeyName(v string) *ListDataSetsResponseBodyDataSets {
	s.DataSetFieldKeyName = &v
	return s
}

func (s *ListDataSetsResponseBodyDataSets) SetDataSetFieldNames(v string) *ListDataSetsResponseBodyDataSets {
	s.DataSetFieldNames = &v
	return s
}

func (s *ListDataSetsResponseBodyDataSets) SetDataSetFileName(v string) *ListDataSetsResponseBodyDataSets {
	s.DataSetFileName = &v
	return s
}

func (s *ListDataSetsResponseBodyDataSets) SetDataSetId(v string) *ListDataSetsResponseBodyDataSets {
	s.DataSetId = &v
	return s
}

func (s *ListDataSetsResponseBodyDataSets) SetDataSetName(v string) *ListDataSetsResponseBodyDataSets {
	s.DataSetName = &v
	return s
}

func (s *ListDataSetsResponseBodyDataSets) SetDataSetReferences(v []*ListDataSetsResponseBodyDataSetsDataSetReferences) *ListDataSetsResponseBodyDataSets {
	s.DataSetReferences = v
	return s
}

func (s *ListDataSetsResponseBodyDataSets) SetDataSetStatus(v int32) *ListDataSetsResponseBodyDataSets {
	s.DataSetStatus = &v
	return s
}

func (s *ListDataSetsResponseBodyDataSets) SetDataSetType(v string) *ListDataSetsResponseBodyDataSets {
	s.DataSetType = &v
	return s
}

func (s *ListDataSetsResponseBodyDataSets) SetIpWhitelistRecognizers(v []*ListDataSetsResponseBodyDataSetsIpWhitelistRecognizers) *ListDataSetsResponseBodyDataSets {
	s.IpWhitelistRecognizers = v
	return s
}

func (s *ListDataSetsResponseBodyDataSets) SetUpdateTime(v int64) *ListDataSetsResponseBodyDataSets {
	s.UpdateTime = &v
	return s
}

func (s *ListDataSetsResponseBodyDataSets) Validate() error {
	if s.DataSetReferences != nil {
		for _, item := range s.DataSetReferences {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.IpWhitelistRecognizers != nil {
		for _, item := range s.IpWhitelistRecognizers {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListDataSetsResponseBodyDataSetsDataSetReferences struct {
	// The data set ID.
	//
	// example:
	//
	// dataset-nhcrmjpx1zsorlaq****
	DataSetId *string `json:"DataSetId,omitempty" xml:"DataSetId,omitempty"`
	// The ID of the rule or playbook associated with the data set.
	//
	// example:
	//
	// 456232
	DataSetReferenceId *string `json:"DataSetReferenceId,omitempty" xml:"DataSetReferenceId,omitempty"`
	// The name of the rule or playbook associated with the data set.
	//
	// example:
	//
	// playbook_name
	DataSetReferenceName *string `json:"DataSetReferenceName,omitempty" xml:"DataSetReferenceName,omitempty"`
	// The type of the service associated with the data set. Valid values:
	//
	// - custom_rule: Custom rule.
	//
	// - playbook: Playbook.
	//
	// example:
	//
	// playbook
	DataSetReferenceType *string `json:"DataSetReferenceType,omitempty" xml:"DataSetReferenceType,omitempty"`
}

func (s ListDataSetsResponseBodyDataSetsDataSetReferences) String() string {
	return dara.Prettify(s)
}

func (s ListDataSetsResponseBodyDataSetsDataSetReferences) GoString() string {
	return s.String()
}

func (s *ListDataSetsResponseBodyDataSetsDataSetReferences) GetDataSetId() *string {
	return s.DataSetId
}

func (s *ListDataSetsResponseBodyDataSetsDataSetReferences) GetDataSetReferenceId() *string {
	return s.DataSetReferenceId
}

func (s *ListDataSetsResponseBodyDataSetsDataSetReferences) GetDataSetReferenceName() *string {
	return s.DataSetReferenceName
}

func (s *ListDataSetsResponseBodyDataSetsDataSetReferences) GetDataSetReferenceType() *string {
	return s.DataSetReferenceType
}

func (s *ListDataSetsResponseBodyDataSetsDataSetReferences) SetDataSetId(v string) *ListDataSetsResponseBodyDataSetsDataSetReferences {
	s.DataSetId = &v
	return s
}

func (s *ListDataSetsResponseBodyDataSetsDataSetReferences) SetDataSetReferenceId(v string) *ListDataSetsResponseBodyDataSetsDataSetReferences {
	s.DataSetReferenceId = &v
	return s
}

func (s *ListDataSetsResponseBodyDataSetsDataSetReferences) SetDataSetReferenceName(v string) *ListDataSetsResponseBodyDataSetsDataSetReferences {
	s.DataSetReferenceName = &v
	return s
}

func (s *ListDataSetsResponseBodyDataSetsDataSetReferences) SetDataSetReferenceType(v string) *ListDataSetsResponseBodyDataSetsDataSetReferences {
	s.DataSetReferenceType = &v
	return s
}

func (s *ListDataSetsResponseBodyDataSetsDataSetReferences) Validate() error {
	return dara.Validate(s)
}

type ListDataSetsResponseBodyDataSetsIpWhitelistRecognizers struct {
	// The automatic recognition status. Valid values:
	//
	// - enabled: Enabled.
	//
	// - disabled: Disabled.
	//
	// example:
	//
	// enabled
	AutoRecognizeStatus *string `json:"AutoRecognizeStatus,omitempty" xml:"AutoRecognizeStatus,omitempty"`
	// The type of IP address recognized by the recognizer. Valid values:
	//
	// - sas_vulnerability_scanner_ip: The IP addresses of the web vulnerability scanner in Security Center.
	//
	// - waf_back_source_ip: The back-to-origin IP addresses of Web Application Firewall (WAF).
	//
	// - ddos_back_source_ip: The back-to-origin IP addresses of Anti-DDoS.
	//
	// - esa_back_source_ip: The back-to-origin node IP addresses of Edge secure acceleration (ESA).
	//
	// - ecs_public_ip: The public IP addresses of Elastic Computing Service (ECS) servers.
	//
	// - slb_public_ip: The public IP addresses of load balancing SLB instances.
	//
	// - vpc_eip: The elastic IP addresses (EIPs).
	//
	// - cdn_back_source_ip: The back-to-origin IP addresses of Content Delivery Network (CDN).
	//
	// - ga_back_source_ip: The back-to-origin IP addresses of Global Accelerator (GA).
	//
	// example:
	//
	// waf_back_source_ip
	IpWhitelistRecognizerType *string `json:"IpWhitelistRecognizerType,omitempty" xml:"IpWhitelistRecognizerType,omitempty"`
	// The recognition scope. Valid values:
	//
	// - current_account: Current account only.
	//
	// - rd_accounts: Multi-account enabled.
	//
	// example:
	//
	// current_account
	RecognizeScope *string `json:"RecognizeScope,omitempty" xml:"RecognizeScope,omitempty"`
	// The time when the data set was updated. The value is a UNIX timestamp. Unit: milliseconds.
	//
	// example:
	//
	// 1713787368000
	UpdateTime *int64 `json:"UpdateTime,omitempty" xml:"UpdateTime,omitempty"`
}

func (s ListDataSetsResponseBodyDataSetsIpWhitelistRecognizers) String() string {
	return dara.Prettify(s)
}

func (s ListDataSetsResponseBodyDataSetsIpWhitelistRecognizers) GoString() string {
	return s.String()
}

func (s *ListDataSetsResponseBodyDataSetsIpWhitelistRecognizers) GetAutoRecognizeStatus() *string {
	return s.AutoRecognizeStatus
}

func (s *ListDataSetsResponseBodyDataSetsIpWhitelistRecognizers) GetIpWhitelistRecognizerType() *string {
	return s.IpWhitelistRecognizerType
}

func (s *ListDataSetsResponseBodyDataSetsIpWhitelistRecognizers) GetRecognizeScope() *string {
	return s.RecognizeScope
}

func (s *ListDataSetsResponseBodyDataSetsIpWhitelistRecognizers) GetUpdateTime() *int64 {
	return s.UpdateTime
}

func (s *ListDataSetsResponseBodyDataSetsIpWhitelistRecognizers) SetAutoRecognizeStatus(v string) *ListDataSetsResponseBodyDataSetsIpWhitelistRecognizers {
	s.AutoRecognizeStatus = &v
	return s
}

func (s *ListDataSetsResponseBodyDataSetsIpWhitelistRecognizers) SetIpWhitelistRecognizerType(v string) *ListDataSetsResponseBodyDataSetsIpWhitelistRecognizers {
	s.IpWhitelistRecognizerType = &v
	return s
}

func (s *ListDataSetsResponseBodyDataSetsIpWhitelistRecognizers) SetRecognizeScope(v string) *ListDataSetsResponseBodyDataSetsIpWhitelistRecognizers {
	s.RecognizeScope = &v
	return s
}

func (s *ListDataSetsResponseBodyDataSetsIpWhitelistRecognizers) SetUpdateTime(v int64) *ListDataSetsResponseBodyDataSetsIpWhitelistRecognizers {
	s.UpdateTime = &v
	return s
}

func (s *ListDataSetsResponseBodyDataSetsIpWhitelistRecognizers) Validate() error {
	return dara.Validate(s)
}
