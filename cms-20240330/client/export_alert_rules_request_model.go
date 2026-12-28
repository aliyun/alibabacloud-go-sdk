// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExportAlertRulesRequest interface {
  dara.Model
  String() string
  GoString() string
  SetAlertRuleIds(v []*string) *ExportAlertRulesRequest
  GetAlertRuleIds() []*string 
  SetFormat(v string) *ExportAlertRulesRequest
  GetFormat() *string 
}

type ExportAlertRulesRequest struct {
  // The list of alert rule IDs to be exported. The query parameter uses a JSON array, and each element is a string.
  // 
  // This parameter is required.
  AlertRuleIds []*string `json:"alertRuleIds,omitempty" xml:"alertRuleIds,omitempty" type:"Repeated"`
  // The export format of the alert rules. The value is case-insensitive. By default, `json` is used to export rules. If you set this parameter to `yaml`, an empty list is returned. Other values result in a parameter error.
  // 
  // example:
  // 
  // json
  Format *string `json:"format,omitempty" xml:"format,omitempty"`
}

func (s ExportAlertRulesRequest) String() string {
  return dara.Prettify(s)
}

func (s ExportAlertRulesRequest) GoString() string {
  return s.String()
}

func (s *ExportAlertRulesRequest) GetAlertRuleIds() []*string  {
  return s.AlertRuleIds
}

func (s *ExportAlertRulesRequest) GetFormat() *string  {
  return s.Format
}

func (s *ExportAlertRulesRequest) SetAlertRuleIds(v []*string) *ExportAlertRulesRequest {
  s.AlertRuleIds = v
  return s
}

func (s *ExportAlertRulesRequest) SetFormat(v string) *ExportAlertRulesRequest {
  s.Format = &v
  return s
}

func (s *ExportAlertRulesRequest) Validate() error {
  return dara.Validate(s)
}

