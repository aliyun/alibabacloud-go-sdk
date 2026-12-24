// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAddonAlertTemplatesResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *GetAddonAlertTemplatesResponseBody
	GetRequestId() *string
	SetRules(v []*GetAddonAlertTemplatesResponseBodyRules) *GetAddonAlertTemplatesResponseBody
	GetRules() []*GetAddonAlertTemplatesResponseBodyRules
}

type GetAddonAlertTemplatesResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 7B8C9281-2EF4-4E5C-91A3-6CA31415A8F0
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The list of add-on alert rule templates. Each element corresponds to an alert rule.
	Rules []*GetAddonAlertTemplatesResponseBodyRules `json:"rules,omitempty" xml:"rules,omitempty" type:"Repeated"`
}

func (s GetAddonAlertTemplatesResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetAddonAlertTemplatesResponseBody) GoString() string {
	return s.String()
}

func (s *GetAddonAlertTemplatesResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetAddonAlertTemplatesResponseBody) GetRules() []*GetAddonAlertTemplatesResponseBodyRules {
	return s.Rules
}

func (s *GetAddonAlertTemplatesResponseBody) SetRequestId(v string) *GetAddonAlertTemplatesResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetAddonAlertTemplatesResponseBody) SetRules(v []*GetAddonAlertTemplatesResponseBodyRules) *GetAddonAlertTemplatesResponseBody {
	s.Rules = v
	return s
}

func (s *GetAddonAlertTemplatesResponseBody) Validate() error {
	if s.Rules != nil {
		for _, item := range s.Rules {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type GetAddonAlertTemplatesResponseBodyRules struct {
	// The annotations of the alert rule. Both keys and values are strings, which are used to supplement information such as alert descriptions.
	//
	// example:
	//
	// {"summary":"Scrape target unreachable"}
	Annotations map[string]*string `json:"annotations,omitempty" xml:"annotations,omitempty"`
	// The duration for which the alert condition must be continuously met.
	//
	// example:
	//
	// 5m
	Duration *string `json:"duration,omitempty" xml:"duration,omitempty"`
	// The name of the group to which the alert rule belongs.
	//
	// example:
	//
	// infra_targets
	Group *string `json:"group,omitempty" xml:"group,omitempty"`
	// The labels of the alert rule. Both keys and values are strings, which can be used to filter rules.
	//
	// example:
	//
	// {"team":"platform"}
	Labels map[string]*string `json:"labels,omitempty" xml:"labels,omitempty"`
	// The severity level of the alert rule.
	//
	// example:
	//
	// P4
	Level *string `json:"level,omitempty" xml:"level,omitempty"`
	// The message content in the alert rule template.
	//
	// example:
	//
	// Scrape target unreachable for 5 consecutive minutes
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The name of the alert rule.
	//
	// example:
	//
	// InstanceDown
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The PromQL expression used to determine whether the alert condition is met.
	//
	// example:
	//
	// up == 0
	PromQL *string `json:"promQL,omitempty" xml:"promQL,omitempty"`
}

func (s GetAddonAlertTemplatesResponseBodyRules) String() string {
	return dara.Prettify(s)
}

func (s GetAddonAlertTemplatesResponseBodyRules) GoString() string {
	return s.String()
}

func (s *GetAddonAlertTemplatesResponseBodyRules) GetAnnotations() map[string]*string {
	return s.Annotations
}

func (s *GetAddonAlertTemplatesResponseBodyRules) GetDuration() *string {
	return s.Duration
}

func (s *GetAddonAlertTemplatesResponseBodyRules) GetGroup() *string {
	return s.Group
}

func (s *GetAddonAlertTemplatesResponseBodyRules) GetLabels() map[string]*string {
	return s.Labels
}

func (s *GetAddonAlertTemplatesResponseBodyRules) GetLevel() *string {
	return s.Level
}

func (s *GetAddonAlertTemplatesResponseBodyRules) GetMessage() *string {
	return s.Message
}

func (s *GetAddonAlertTemplatesResponseBodyRules) GetName() *string {
	return s.Name
}

func (s *GetAddonAlertTemplatesResponseBodyRules) GetPromQL() *string {
	return s.PromQL
}

func (s *GetAddonAlertTemplatesResponseBodyRules) SetAnnotations(v map[string]*string) *GetAddonAlertTemplatesResponseBodyRules {
	s.Annotations = v
	return s
}

func (s *GetAddonAlertTemplatesResponseBodyRules) SetDuration(v string) *GetAddonAlertTemplatesResponseBodyRules {
	s.Duration = &v
	return s
}

func (s *GetAddonAlertTemplatesResponseBodyRules) SetGroup(v string) *GetAddonAlertTemplatesResponseBodyRules {
	s.Group = &v
	return s
}

func (s *GetAddonAlertTemplatesResponseBodyRules) SetLabels(v map[string]*string) *GetAddonAlertTemplatesResponseBodyRules {
	s.Labels = v
	return s
}

func (s *GetAddonAlertTemplatesResponseBodyRules) SetLevel(v string) *GetAddonAlertTemplatesResponseBodyRules {
	s.Level = &v
	return s
}

func (s *GetAddonAlertTemplatesResponseBodyRules) SetMessage(v string) *GetAddonAlertTemplatesResponseBodyRules {
	s.Message = &v
	return s
}

func (s *GetAddonAlertTemplatesResponseBodyRules) SetName(v string) *GetAddonAlertTemplatesResponseBodyRules {
	s.Name = &v
	return s
}

func (s *GetAddonAlertTemplatesResponseBodyRules) SetPromQL(v string) *GetAddonAlertTemplatesResponseBodyRules {
	s.PromQL = &v
	return s
}

func (s *GetAddonAlertTemplatesResponseBodyRules) Validate() error {
	return dara.Validate(s)
}
