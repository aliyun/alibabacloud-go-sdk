// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExportAlertRulesShrinkRequest interface {
  dara.Model
  String() string
  GoString() string
  SetAlertRuleIdsShrink(v string) *ExportAlertRulesShrinkRequest
  GetAlertRuleIdsShrink() *string 
  SetFormat(v string) *ExportAlertRulesShrinkRequest
  GetFormat() *string 
}

type ExportAlertRulesShrinkRequest struct {
  // The list of alert rule IDs to be exported. The query parameter uses a JSON array, and each element is a string.
  // 
  // This parameter is required.
  AlertRuleIdsShrink *string `json:"alertRuleIds,omitempty" xml:"alertRuleIds,omitempty"`
  // The export format of the alert rules. The value is case-insensitive. By default, `json` is used to export rules. If you set this parameter to `yaml`, an empty list is returned. Other values result in a parameter error.
  // 
  // example:
  // 
  // json
  Format *string `json:"format,omitempty" xml:"format,omitempty"`
}

func (s ExportAlertRulesShrinkRequest) String() string {
  return dara.Prettify(s)
}

func (s ExportAlertRulesShrinkRequest) GoString() string {
  return s.String()
}

func (s *ExportAlertRulesShrinkRequest) GetAlertRuleIdsShrink() *string  {
  return s.AlertRuleIdsShrink
}

func (s *ExportAlertRulesShrinkRequest) GetFormat() *string  {
  return s.Format
}

func (s *ExportAlertRulesShrinkRequest) SetAlertRuleIdsShrink(v string) *ExportAlertRulesShrinkRequest {
  s.AlertRuleIdsShrink = &v
  return s
}

func (s *ExportAlertRulesShrinkRequest) SetFormat(v string) *ExportAlertRulesShrinkRequest {
  s.Format = &v
  return s
}

func (s *ExportAlertRulesShrinkRequest) Validate() error {
  return dara.Validate(s)
}

