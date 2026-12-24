// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iExportAlertRulesResponseBody interface {
  dara.Model
  String() string
  GoString() string
  SetData(v []interface{}) *ExportAlertRulesResponseBody
  GetData() []interface{} 
  SetRequestId(v string) *ExportAlertRulesResponseBody
  GetRequestId() *string 
}

type ExportAlertRulesResponseBody struct {
  // The list of exported alert rules. Each element is a JSON object that represents a rule. If no rules are found, an empty array is returned.
  Data []interface{} `json:"data,omitempty" xml:"data,omitempty" type:"Repeated"`
  // Id of the request
  // 
  // example:
  // 
  // 8d79aa18-21f9-4ff5-a6ec-ca4fd88cb718
  RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s ExportAlertRulesResponseBody) String() string {
  return dara.Prettify(s)
}

func (s ExportAlertRulesResponseBody) GoString() string {
  return s.String()
}

func (s *ExportAlertRulesResponseBody) GetData() []interface{}  {
  return s.Data
}

func (s *ExportAlertRulesResponseBody) GetRequestId() *string  {
  return s.RequestId
}

func (s *ExportAlertRulesResponseBody) SetData(v []interface{}) *ExportAlertRulesResponseBody {
  s.Data = v
  return s
}

func (s *ExportAlertRulesResponseBody) SetRequestId(v string) *ExportAlertRulesResponseBody {
  s.RequestId = &v
  return s
}

func (s *ExportAlertRulesResponseBody) Validate() error {
  return dara.Validate(s)
}

