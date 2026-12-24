// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListIncidentInvestigationsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetIncidentInvestigations(v []*ListIncidentInvestigationsResponseBodyIncidentInvestigations) *ListIncidentInvestigationsResponseBody
	GetIncidentInvestigations() []*ListIncidentInvestigationsResponseBodyIncidentInvestigations
	SetMaxResults(v int32) *ListIncidentInvestigationsResponseBody
	GetMaxResults() *int32
	SetNextToken(v string) *ListIncidentInvestigationsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListIncidentInvestigationsResponseBody
	GetRequestId() *string
}

type ListIncidentInvestigationsResponseBody struct {
	// The list of AI investigation records for the current incident.
	IncidentInvestigations []*ListIncidentInvestigationsResponseBodyIncidentInvestigations `json:"IncidentInvestigations,omitempty" xml:"IncidentInvestigations,omitempty" type:"Repeated"`
	// The reserved field for the number of entries per page. The current operation does not paginate based on this field, and the returned value may be empty.
	//
	// example:
	//
	// 100
	MaxResults *int32 `json:"MaxResults,omitempty" xml:"MaxResults,omitempty"`
	// The reserved token for the next page. The current operation does not support pagination based on this token, and the returned value may be empty.
	//
	// example:
	//
	// AAAAASLVeIxed4466E0LVmGkzwS6hJKd9DGVGMDRM6Lu****
	NextToken *string `json:"NextToken,omitempty" xml:"NextToken,omitempty"`
	// The unique identifier of the request. You can use this ID to troubleshoot issues.
	//
	// example:
	//
	// 4A15D31E-B38B-5F7F-8DC0-1C74408875AA
	RequestId *string `json:"RequestId,omitempty" xml:"RequestId,omitempty"`
}

func (s ListIncidentInvestigationsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentInvestigationsResponseBody) GoString() string {
	return s.String()
}

func (s *ListIncidentInvestigationsResponseBody) GetIncidentInvestigations() []*ListIncidentInvestigationsResponseBodyIncidentInvestigations {
	return s.IncidentInvestigations
}

func (s *ListIncidentInvestigationsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListIncidentInvestigationsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListIncidentInvestigationsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListIncidentInvestigationsResponseBody) SetIncidentInvestigations(v []*ListIncidentInvestigationsResponseBodyIncidentInvestigations) *ListIncidentInvestigationsResponseBody {
	s.IncidentInvestigations = v
	return s
}

func (s *ListIncidentInvestigationsResponseBody) SetMaxResults(v int32) *ListIncidentInvestigationsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListIncidentInvestigationsResponseBody) SetNextToken(v string) *ListIncidentInvestigationsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListIncidentInvestigationsResponseBody) SetRequestId(v string) *ListIncidentInvestigationsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListIncidentInvestigationsResponseBody) Validate() error {
	if s.IncidentInvestigations != nil {
		for _, item := range s.IncidentInvestigations {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListIncidentInvestigationsResponseBodyIncidentInvestigations struct {
	// The name of the alert that triggered the current AI investigation.
	//
	// example:
	//
	// Webshell alert
	IncidentInvestigationAlertName *string `json:"IncidentInvestigationAlertName,omitempty" xml:"IncidentInvestigationAlertName,omitempty"`
	// The evaluation conclusion provided by AI based on the investigation results.
	//
	// example:
	//
	// The existing evidence is insufficient to confirm whether the attack chain is complete. Supplement the associated logs for further analysis
	IncidentInvestigationConclusion *string `json:"IncidentInvestigationConclusion,omitempty" xml:"IncidentInvestigationConclusion,omitempty"`
	// The display ID of the investigation report. You can pass this value as IncidentInvestigationDisplayId to the GetIncidentInvestigation operation to query the report details.
	//
	// example:
	//
	// 755616bb5d63046c1e4f62ea872a****
	IncidentInvestigationDisplayId *string `json:"IncidentInvestigationDisplayId,omitempty" xml:"IncidentInvestigationDisplayId,omitempty"`
	// The end time of the AI investigation. The value is a UNIX timestamp in seconds. If the execution end time is not recorded, the last update time of the investigation record is used. If neither is available, the value is empty.
	//
	// example:
	//
	// 1786195753
	IncidentInvestigationEndTime *int64 `json:"IncidentInvestigationEndTime,omitempty" xml:"IncidentInvestigationEndTime,omitempty"`
	// The unique identifier of the investigation report. You can pass this value as IncidentInvestigationId to the GetIncidentInvestigation operation to query the report details.
	//
	// example:
	//
	// 951a6a0b-14c7-4332-ace6-bff21c******
	IncidentInvestigationId *string `json:"IncidentInvestigationId,omitempty" xml:"IncidentInvestigationId,omitempty"`
	// The start time of the AI investigation. The value is a UNIX timestamp in seconds. If the execution start time is not recorded, the creation time of the investigation record is used. If neither is available, the value is empty.
	//
	// example:
	//
	// 1786195533
	IncidentInvestigationStartTime *int64 `json:"IncidentInvestigationStartTime,omitempty" xml:"IncidentInvestigationStartTime,omitempty"`
	// The evaluation category of the investigation report. Valid values: real_attack: real attack. blocked: blocked risk. false_positive: suspected false positive. insufficient_information_to_evaluate: insufficient information to evaluate.
	//
	// example:
	//
	// insufficient_information_to_evaluate
	IncidentInvestigationStatus *string `json:"IncidentInvestigationStatus,omitempty" xml:"IncidentInvestigationStatus,omitempty"`
	// The summary of the investigation report, which outlines the incident clues and analysis results.
	//
	// example:
	//
	// A suspicious file was detected, and the existing evidence is insufficient to confirm whether the attack was successful
	IncidentInvestigationSummary *string `json:"IncidentInvestigationSummary,omitempty" xml:"IncidentInvestigationSummary,omitempty"`
	// The unique identifier of the incident to which the investigation record belongs.
	//
	// example:
	//
	// 85ea4241-798f-4684-a876-65d4f0c3****
	IncidentUuid *string `json:"IncidentUuid,omitempty" xml:"IncidentUuid,omitempty"`
}

func (s ListIncidentInvestigationsResponseBodyIncidentInvestigations) String() string {
	return dara.Prettify(s)
}

func (s ListIncidentInvestigationsResponseBodyIncidentInvestigations) GoString() string {
	return s.String()
}

func (s *ListIncidentInvestigationsResponseBodyIncidentInvestigations) GetIncidentInvestigationAlertName() *string {
	return s.IncidentInvestigationAlertName
}

func (s *ListIncidentInvestigationsResponseBodyIncidentInvestigations) GetIncidentInvestigationConclusion() *string {
	return s.IncidentInvestigationConclusion
}

func (s *ListIncidentInvestigationsResponseBodyIncidentInvestigations) GetIncidentInvestigationDisplayId() *string {
	return s.IncidentInvestigationDisplayId
}

func (s *ListIncidentInvestigationsResponseBodyIncidentInvestigations) GetIncidentInvestigationEndTime() *int64 {
	return s.IncidentInvestigationEndTime
}

func (s *ListIncidentInvestigationsResponseBodyIncidentInvestigations) GetIncidentInvestigationId() *string {
	return s.IncidentInvestigationId
}

func (s *ListIncidentInvestigationsResponseBodyIncidentInvestigations) GetIncidentInvestigationStartTime() *int64 {
	return s.IncidentInvestigationStartTime
}

func (s *ListIncidentInvestigationsResponseBodyIncidentInvestigations) GetIncidentInvestigationStatus() *string {
	return s.IncidentInvestigationStatus
}

func (s *ListIncidentInvestigationsResponseBodyIncidentInvestigations) GetIncidentInvestigationSummary() *string {
	return s.IncidentInvestigationSummary
}

func (s *ListIncidentInvestigationsResponseBodyIncidentInvestigations) GetIncidentUuid() *string {
	return s.IncidentUuid
}

func (s *ListIncidentInvestigationsResponseBodyIncidentInvestigations) SetIncidentInvestigationAlertName(v string) *ListIncidentInvestigationsResponseBodyIncidentInvestigations {
	s.IncidentInvestigationAlertName = &v
	return s
}

func (s *ListIncidentInvestigationsResponseBodyIncidentInvestigations) SetIncidentInvestigationConclusion(v string) *ListIncidentInvestigationsResponseBodyIncidentInvestigations {
	s.IncidentInvestigationConclusion = &v
	return s
}

func (s *ListIncidentInvestigationsResponseBodyIncidentInvestigations) SetIncidentInvestigationDisplayId(v string) *ListIncidentInvestigationsResponseBodyIncidentInvestigations {
	s.IncidentInvestigationDisplayId = &v
	return s
}

func (s *ListIncidentInvestigationsResponseBodyIncidentInvestigations) SetIncidentInvestigationEndTime(v int64) *ListIncidentInvestigationsResponseBodyIncidentInvestigations {
	s.IncidentInvestigationEndTime = &v
	return s
}

func (s *ListIncidentInvestigationsResponseBodyIncidentInvestigations) SetIncidentInvestigationId(v string) *ListIncidentInvestigationsResponseBodyIncidentInvestigations {
	s.IncidentInvestigationId = &v
	return s
}

func (s *ListIncidentInvestigationsResponseBodyIncidentInvestigations) SetIncidentInvestigationStartTime(v int64) *ListIncidentInvestigationsResponseBodyIncidentInvestigations {
	s.IncidentInvestigationStartTime = &v
	return s
}

func (s *ListIncidentInvestigationsResponseBodyIncidentInvestigations) SetIncidentInvestigationStatus(v string) *ListIncidentInvestigationsResponseBodyIncidentInvestigations {
	s.IncidentInvestigationStatus = &v
	return s
}

func (s *ListIncidentInvestigationsResponseBodyIncidentInvestigations) SetIncidentInvestigationSummary(v string) *ListIncidentInvestigationsResponseBodyIncidentInvestigations {
	s.IncidentInvestigationSummary = &v
	return s
}

func (s *ListIncidentInvestigationsResponseBodyIncidentInvestigations) SetIncidentUuid(v string) *ListIncidentInvestigationsResponseBodyIncidentInvestigations {
	s.IncidentUuid = &v
	return s
}

func (s *ListIncidentInvestigationsResponseBodyIncidentInvestigations) Validate() error {
	return dara.Validate(s)
}
