// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAlertEventIntegrationPolicyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAlertEventIntegrationPolicy(v *AlertEventIntegrationPolicyForView) *GetAlertEventIntegrationPolicyResponseBody
	GetAlertEventIntegrationPolicy() *AlertEventIntegrationPolicyForView
	SetRequestId(v string) *GetAlertEventIntegrationPolicyResponseBody
	GetRequestId() *string
}

type GetAlertEventIntegrationPolicyResponseBody struct {
	// The integration object.
	//
	// example:
	//
	// {
	//
	//     "alertEventIntegrationPolicyId": "123123123123123123123",
	//
	//     "alertEventIntegrationPolicyName": "My History",
	//
	//     "createTime": 1749451889000,
	//
	//     "defaultIntegrationRule": false,
	//
	//     "description": "This is a note",
	//
	//     "enabled": true,
	//
	//     "token": "10-123123123123",
	//
	//     "transformerSetting": [
	//
	//       {
	//
	//         "source": "data.subject",
	//
	//         "target": "SUBJECT",
	//
	//         "type": "SET_FIELD"
	//
	//       },
	//
	//       {
	//
	//         "source": "data.severity",
	//
	//         "target": "SEVERITY",
	//
	//         "type": "SET_FIELD"
	//
	//       },
	//
	//       {
	//
	//         "source": "data.startAlarmTime",
	//
	//         "target": "TIME",
	//
	//         "type": "SET_FIELD"
	//
	//       },
	//
	//       {
	//
	//         "source": "data.source",
	//
	//         "target": "SOURCE",
	//
	//         "type": "SET_FIELD"
	//
	//       },
	//
	//       {
	//
	//         "source": "data.status",
	//
	//         "target": "STATUS",
	//
	//         "type": "SET_FIELD"
	//
	//       },
	//
	//       {
	//
	//         "labelKey": "mylables",
	//
	//         "target": "LABELS",
	//
	//         "type": "SET_FIELD",
	//
	//         "value": "mytest001"
	//
	//       },
	//
	//       {
	//
	//         "labelKey": "tags",
	//
	//         "source": "data.resource.tags",
	//
	//         "target": "RESOURCE_TAGS",
	//
	//         "type": "SET_FIELD"
	//
	//       }
	//
	//     ],
	//
	//     "type": "ALERT_CUSTOM",
	//
	//     "updateTime": 1749611870000
	//
	//   }
	AlertEventIntegrationPolicy *AlertEventIntegrationPolicyForView `json:"alertEventIntegrationPolicy,omitempty" xml:"alertEventIntegrationPolicy,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 0B9377D9-C56B-5C2E-A8A4-A01D6CC3F4B8
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetAlertEventIntegrationPolicyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAlertEventIntegrationPolicyResponseBody) GoString() string {
	return s.String()
}

func (s *GetAlertEventIntegrationPolicyResponseBody) GetAlertEventIntegrationPolicy() *AlertEventIntegrationPolicyForView {
	return s.AlertEventIntegrationPolicy
}

func (s *GetAlertEventIntegrationPolicyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAlertEventIntegrationPolicyResponseBody) SetAlertEventIntegrationPolicy(v *AlertEventIntegrationPolicyForView) *GetAlertEventIntegrationPolicyResponseBody {
	s.AlertEventIntegrationPolicy = v
	return s
}

func (s *GetAlertEventIntegrationPolicyResponseBody) SetRequestId(v string) *GetAlertEventIntegrationPolicyResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAlertEventIntegrationPolicyResponseBody) Validate() error {
	if s.AlertEventIntegrationPolicy != nil {
		if err := s.AlertEventIntegrationPolicy.Validate(); err != nil {
			return err
		}
	}
	return nil
}
