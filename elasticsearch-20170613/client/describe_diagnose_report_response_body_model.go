// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDescribeDiagnoseReportResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DescribeDiagnoseReportResponseBody
	GetRequestId() *string
	SetResult(v *DescribeDiagnoseReportResponseBodyResult) *DescribeDiagnoseReportResponseBody
	GetResult() *DescribeDiagnoseReportResponseBodyResult
}

type DescribeDiagnoseReportResponseBody struct {
	// The request ID.
	//
	// example:
	//
	// 5FFD9ED4-C2EC-4E89-B22B-1ACB6FE1****
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
	// The returned result.
	Result *DescribeDiagnoseReportResponseBodyResult `json:"Result,omitempty" xml:"Result,omitempty" type:"Struct"`
}

func (s DescribeDiagnoseReportResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DescribeDiagnoseReportResponseBody) GoString() string {
	return s.String()
}

func (s *DescribeDiagnoseReportResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DescribeDiagnoseReportResponseBody) GetResult() *DescribeDiagnoseReportResponseBodyResult {
	return s.Result
}

func (s *DescribeDiagnoseReportResponseBody) SetRequestId(v string) *DescribeDiagnoseReportResponseBody {
	s.RequestId = &v
	return s
}

func (s *DescribeDiagnoseReportResponseBody) SetResult(v *DescribeDiagnoseReportResponseBodyResult) *DescribeDiagnoseReportResponseBody {
	s.Result = v
	return s
}

func (s *DescribeDiagnoseReportResponseBody) Validate() error {
	if s.Result != nil {
		if err := s.Result.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeDiagnoseReportResponseBodyResult struct {
	// The timestamp when the report was created. Unit: milliseconds.
	//
	// example:
	//
	// 1535745731000
	CreateTime *int64 `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The list of diagnostic items in the report.
	DiagnoseItems []*DescribeDiagnoseReportResponseBodyResultDiagnoseItems `json:"diagnoseItems,omitempty" xml:"diagnoseItems,omitempty" type:"Repeated"`
	// The diagnostic mode. Valid values: RULE and AGENT.
	//
	// example:
	//
	// RULE
	DiagnosisMode *string `json:"diagnosisMode,omitempty" xml:"diagnosisMode,omitempty"`
	// The overall health status of the cluster in the report. Valid values: GREEN, YELLOW, RED, and UNKNOWN.
	//
	// example:
	//
	// YELLOW
	Health *string `json:"health,omitempty" xml:"health,omitempty"`
	// The instance ID of the diagnosed instance.
	//
	// example:
	//
	// es-cn-abc
	InstanceId *string `json:"instanceId,omitempty" xml:"instanceId,omitempty"`
	// The list of diagnostic item details. This parameter may be empty if details are not required.
	Items []*DescribeDiagnoseReportResponseBodyResultItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The report ID.
	//
	// example:
	//
	// trigger__2020-08-17T17:09:02
	ReportId *string `json:"reportId,omitempty" xml:"reportId,omitempty"`
	// The diagnostic status. Valid values: SUCCESS, FAILED, and RUNNING.
	//
	// example:
	//
	// SUCCESS
	State *string `json:"state,omitempty" xml:"state,omitempty"`
	// The trigger method for health diagnostics. Valid values: SYSTEM (automatically triggered by the system), INNER (internally triggered), and USER (manually triggered by the user).
	//
	// example:
	//
	// SYSTEM
	Trigger *string `json:"trigger,omitempty" xml:"trigger,omitempty"`
}

func (s DescribeDiagnoseReportResponseBodyResult) String() string {
	return dara.Prettify(s)
}

func (s DescribeDiagnoseReportResponseBodyResult) GoString() string {
	return s.String()
}

func (s *DescribeDiagnoseReportResponseBodyResult) GetCreateTime() *int64 {
	return s.CreateTime
}

func (s *DescribeDiagnoseReportResponseBodyResult) GetDiagnoseItems() []*DescribeDiagnoseReportResponseBodyResultDiagnoseItems {
	return s.DiagnoseItems
}

func (s *DescribeDiagnoseReportResponseBodyResult) GetDiagnosisMode() *string {
	return s.DiagnosisMode
}

func (s *DescribeDiagnoseReportResponseBodyResult) GetHealth() *string {
	return s.Health
}

func (s *DescribeDiagnoseReportResponseBodyResult) GetInstanceId() *string {
	return s.InstanceId
}

func (s *DescribeDiagnoseReportResponseBodyResult) GetItems() []*DescribeDiagnoseReportResponseBodyResultItems {
	return s.Items
}

func (s *DescribeDiagnoseReportResponseBodyResult) GetReportId() *string {
	return s.ReportId
}

func (s *DescribeDiagnoseReportResponseBodyResult) GetState() *string {
	return s.State
}

func (s *DescribeDiagnoseReportResponseBodyResult) GetTrigger() *string {
	return s.Trigger
}

func (s *DescribeDiagnoseReportResponseBodyResult) SetCreateTime(v int64) *DescribeDiagnoseReportResponseBodyResult {
	s.CreateTime = &v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResult) SetDiagnoseItems(v []*DescribeDiagnoseReportResponseBodyResultDiagnoseItems) *DescribeDiagnoseReportResponseBodyResult {
	s.DiagnoseItems = v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResult) SetDiagnosisMode(v string) *DescribeDiagnoseReportResponseBodyResult {
	s.DiagnosisMode = &v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResult) SetHealth(v string) *DescribeDiagnoseReportResponseBodyResult {
	s.Health = &v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResult) SetInstanceId(v string) *DescribeDiagnoseReportResponseBodyResult {
	s.InstanceId = &v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResult) SetItems(v []*DescribeDiagnoseReportResponseBodyResultItems) *DescribeDiagnoseReportResponseBodyResult {
	s.Items = v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResult) SetReportId(v string) *DescribeDiagnoseReportResponseBodyResult {
	s.ReportId = &v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResult) SetState(v string) *DescribeDiagnoseReportResponseBodyResult {
	s.State = &v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResult) SetTrigger(v string) *DescribeDiagnoseReportResponseBodyResult {
	s.Trigger = &v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResult) Validate() error {
	if s.DiagnoseItems != nil {
		for _, item := range s.DiagnoseItems {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type DescribeDiagnoseReportResponseBodyResultDiagnoseItems struct {
	// The details of the diagnostic item.
	Detail *DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail `json:"detail,omitempty" xml:"detail,omitempty" type:"Struct"`
	// The health status of the diagnostic item. Valid values: GREEN, YELLOW, RED, and UNKNOWN.
	//
	// example:
	//
	// YELLOW
	Health *string `json:"health,omitempty" xml:"health,omitempty"`
	// The name of the diagnostic item.
	//
	// example:
	//
	// IndexAliasUseDiagnostic
	Item *string `json:"item,omitempty" xml:"item,omitempty"`
}

func (s DescribeDiagnoseReportResponseBodyResultDiagnoseItems) String() string {
	return dara.Prettify(s)
}

func (s DescribeDiagnoseReportResponseBodyResultDiagnoseItems) GoString() string {
	return s.String()
}

func (s *DescribeDiagnoseReportResponseBodyResultDiagnoseItems) GetDetail() *DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail {
	return s.Detail
}

func (s *DescribeDiagnoseReportResponseBodyResultDiagnoseItems) GetHealth() *string {
	return s.Health
}

func (s *DescribeDiagnoseReportResponseBodyResultDiagnoseItems) GetItem() *string {
	return s.Item
}

func (s *DescribeDiagnoseReportResponseBodyResultDiagnoseItems) SetDetail(v *DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail) *DescribeDiagnoseReportResponseBodyResultDiagnoseItems {
	s.Detail = v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResultDiagnoseItems) SetHealth(v string) *DescribeDiagnoseReportResponseBodyResultDiagnoseItems {
	s.Health = &v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResultDiagnoseItems) SetItem(v string) *DescribeDiagnoseReportResponseBodyResultDiagnoseItems {
	s.Item = &v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResultDiagnoseItems) Validate() error {
	if s.Detail != nil {
		if err := s.Detail.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail struct {
	// The description of the diagnostic item.
	//
	// example:
	//
	// Check whether the number of replica shards is optimal and easy to maintain
	Desc *string `json:"desc,omitempty" xml:"desc,omitempty"`
	// The full name of the diagnostic item.
	//
	// example:
	//
	// Number of Replica Shards
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The diagnostic result.
	//
	// example:
	//
	// You may need to adjust the numbers of replica shards of some indices as follows: [geoname08 : 0 -&gt; 1][geoname09 : 0 -&gt; 1][geonametest01 : 0 -&gt; 1]
	Result *string `json:"result,omitempty" xml:"result,omitempty"`
	// The diagnostic suggestion.
	//
	// example:
	//
	// You can call the following function in the Elasticsearch API....
	Suggest *string `json:"suggest,omitempty" xml:"suggest,omitempty"`
	// The type of the diagnostic result. Valid values: TEXT (text description), CONSOLE_API (triggered by the console), and ES_API (triggered by the API).
	//
	// example:
	//
	// ES_API
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail) String() string {
	return dara.Prettify(s)
}

func (s DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail) GoString() string {
	return s.String()
}

func (s *DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail) GetDesc() *string {
	return s.Desc
}

func (s *DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail) GetName() *string {
	return s.Name
}

func (s *DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail) GetResult() *string {
	return s.Result
}

func (s *DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail) GetSuggest() *string {
	return s.Suggest
}

func (s *DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail) GetType() *string {
	return s.Type
}

func (s *DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail) SetDesc(v string) *DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail {
	s.Desc = &v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail) SetName(v string) *DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail {
	s.Name = &v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail) SetResult(v string) *DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail {
	s.Result = &v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail) SetSuggest(v string) *DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail {
	s.Suggest = &v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail) SetType(v string) *DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail {
	s.Type = &v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResultDiagnoseItemsDetail) Validate() error {
	return dara.Validate(s)
}

type DescribeDiagnoseReportResponseBodyResultItems struct {
	// The description of the diagnostic conclusion.
	//
	// example:
	//
	// Everything is normal
	Desc *string `json:"desc,omitempty" xml:"desc,omitempty"`
	// The diagnostic details. This parameter is empty if details are not required.
	//
	// example:
	//
	// {"result":"Everything is normal","name":"Cluster health","suggest":"","type":"TEXT","desc":"Check the cluster health status.","score":100,"state":"GREEN"}
	Detail map[string]interface{} `json:"detail,omitempty" xml:"detail,omitempty"`
	// The code of the diagnostic item.
	//
	// example:
	//
	// cluster.health
	Item *string `json:"item,omitempty" xml:"item,omitempty"`
	// The name of the diagnostic item.
	//
	// example:
	//
	// Cluster health
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The health status of the diagnostic item. Valid values: GREEN, YELLOW, and RED.
	//
	// example:
	//
	// GREEN
	State *string `json:"state,omitempty" xml:"state,omitempty"`
	// The handling suggestion.
	//
	// example:
	//
	// Monitor GC
	Suggest *string `json:"suggest,omitempty" xml:"suggest,omitempty"`
}

func (s DescribeDiagnoseReportResponseBodyResultItems) String() string {
	return dara.Prettify(s)
}

func (s DescribeDiagnoseReportResponseBodyResultItems) GoString() string {
	return s.String()
}

func (s *DescribeDiagnoseReportResponseBodyResultItems) GetDesc() *string {
	return s.Desc
}

func (s *DescribeDiagnoseReportResponseBodyResultItems) GetDetail() map[string]interface{} {
	return s.Detail
}

func (s *DescribeDiagnoseReportResponseBodyResultItems) GetItem() *string {
	return s.Item
}

func (s *DescribeDiagnoseReportResponseBodyResultItems) GetName() *string {
	return s.Name
}

func (s *DescribeDiagnoseReportResponseBodyResultItems) GetState() *string {
	return s.State
}

func (s *DescribeDiagnoseReportResponseBodyResultItems) GetSuggest() *string {
	return s.Suggest
}

func (s *DescribeDiagnoseReportResponseBodyResultItems) SetDesc(v string) *DescribeDiagnoseReportResponseBodyResultItems {
	s.Desc = &v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResultItems) SetDetail(v map[string]interface{}) *DescribeDiagnoseReportResponseBodyResultItems {
	s.Detail = v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResultItems) SetItem(v string) *DescribeDiagnoseReportResponseBodyResultItems {
	s.Item = &v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResultItems) SetName(v string) *DescribeDiagnoseReportResponseBodyResultItems {
	s.Name = &v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResultItems) SetState(v string) *DescribeDiagnoseReportResponseBodyResultItems {
	s.State = &v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResultItems) SetSuggest(v string) *DescribeDiagnoseReportResponseBodyResultItems {
	s.Suggest = &v
	return s
}

func (s *DescribeDiagnoseReportResponseBodyResultItems) Validate() error {
	return dara.Validate(s)
}
