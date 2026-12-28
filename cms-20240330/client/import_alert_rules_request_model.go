// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iImportAlertRulesRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v string) *ImportAlertRulesRequest
	GetBody() *string
	SetFormat(v string) *ImportAlertRulesRequest
	GetFormat() *string
	SetImportMode(v string) *ImportAlertRulesRequest
	GetImportMode() *string
	SetRuleConfig(v string) *ImportAlertRulesRequest
	GetRuleConfig() *string
	SetWorkspace(v string) *ImportAlertRulesRequest
	GetWorkspace() *string
}

type ImportAlertRulesRequest struct {
	// The text of the alert rules to be imported. When format is set to json, pass the JSON array text of rules in the CloudMonitor 2.0 export format. When format is set to prometheusYaml, pass the PrometheusRule YAML text to import the alert rules within it.
	//
	// example:
	//
	// metadata:
	//
	//   name: test-rule-set
	//
	// spec:
	//
	//   groups:
	//
	//     - name: node-alerts
	//
	//       interval: 2m
	//
	//       rules:
	//
	//         - alert: HighCpuUsage
	//
	//           expr: node_cpu_usage > 90
	//
	//           for: 5m
	//
	//           labels:
	//
	//             severity: critical
	Body *string `json:"body,omitempty" xml:"body,omitempty"`
	// The format of the import rules text. json indicates a CloudMonitor 2.0 rule JSON array, and prometheusYaml indicates PrometheusRule YAML. Default value: json.
	//
	// example:
	//
	// prometheusYaml
	Format *string `json:"format,omitempty" xml:"format,omitempty"`
	// The processing method for alert rules with the same name in the destination workspace. The default value append creates new rules and allows duplicate names. When sync is used, a new rule is created if no rule with the same name exists. If only one rule with the same name exists, it is overwritten and the original notification configuration is retained. If multiple rules with the same name exist, the import is skipped and a prompt is returned.
	//
	// example:
	//
	// append
	ImportMode *string `json:"importMode,omitempty" xml:"importMode,omitempty"`
	// The common configuration JSON text used only when format is set to prometheusYaml. All imported rules share this configuration. datasource specifies the Prometheus data source, where type is PROMETHEUS_DS and instanceId is the instance ID. bizSource specifies the business source of the rules.
	//
	// example:
	//
	// {"datasource":{"type":"PROMETHEUS_DS","instanceId":"prom-demo","regionId":"cn-hangzhou"},"bizSource":"managed_service_for_prometheus"}
	RuleConfig *string `json:"ruleConfig,omitempty" xml:"ruleConfig,omitempty"`
	// The identifier of the destination workspace. If omitted, the default workspace of the current account in the requested region is used.
	//
	// example:
	//
	// default-cms-1234567890123456-cn-hangzhou
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s ImportAlertRulesRequest) String() string {
	return dara.Prettify(s)
}

func (s ImportAlertRulesRequest) GoString() string {
	return s.String()
}

func (s *ImportAlertRulesRequest) GetBody() *string {
	return s.Body
}

func (s *ImportAlertRulesRequest) GetFormat() *string {
	return s.Format
}

func (s *ImportAlertRulesRequest) GetImportMode() *string {
	return s.ImportMode
}

func (s *ImportAlertRulesRequest) GetRuleConfig() *string {
	return s.RuleConfig
}

func (s *ImportAlertRulesRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *ImportAlertRulesRequest) SetBody(v string) *ImportAlertRulesRequest {
	s.Body = &v
	return s
}

func (s *ImportAlertRulesRequest) SetFormat(v string) *ImportAlertRulesRequest {
	s.Format = &v
	return s
}

func (s *ImportAlertRulesRequest) SetImportMode(v string) *ImportAlertRulesRequest {
	s.ImportMode = &v
	return s
}

func (s *ImportAlertRulesRequest) SetRuleConfig(v string) *ImportAlertRulesRequest {
	s.RuleConfig = &v
	return s
}

func (s *ImportAlertRulesRequest) SetWorkspace(v string) *ImportAlertRulesRequest {
	s.Workspace = &v
	return s
}

func (s *ImportAlertRulesRequest) Validate() error {
	return dara.Validate(s)
}
