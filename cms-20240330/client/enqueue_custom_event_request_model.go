// This file is auto-generated, don't edit it. Thanks.
package client

import (
  "github.com/alibabacloud-go/tea/dara"
)

type iEnqueueCustomEventRequest interface {
  dara.Model
  String() string
  GoString() string
  SetBody(v string) *EnqueueCustomEventRequest
  GetBody() *string 
  SetDebug(v bool) *EnqueueCustomEventRequest
  GetDebug() *bool 
  SetSign(v string) *EnqueueCustomEventRequest
  GetSign() *string 
  SetTimestamp(v string) *EnqueueCustomEventRequest
  GetTimestamp() *string 
}

type EnqueueCustomEventRequest struct {
  // The raw event content to report. Use a non-empty JSON object for a single event, or an array of non-empty JSON objects for batch events. Event fields are transformed according to the mapping rules of the selected event integration.
  // 
  // example:
  // 
  // {"type":"ALERT","source":"regression-test","subject":"Regression test event","severity":"WARNING","status":"OCCURRED","data":{"test":true}}
  Body *string `json:"body,omitempty" xml:"body,omitempty"`
  // Specifies whether to return the transformed event details. Set this parameter to true to verify the field mapping results of the event integration.
  Debug *bool `json:"debug,omitempty" xml:"debug,omitempty"`
  // The request signature. Required if a signature key is configured for the event integration. Concatenate the timestamp, a line feed (
  // 
  // ), and the integration signature key in sequence. Calculate the HMAC-SHA256 hash using the key, with the input encoded in UTF-8 and the result encoded in Base64. When appending the signature to the request URL, URL-encode the query parameter value.
  // 
  // example:
  // 
  // 4kFwVxOoHHd2sIrATw9l4JMkW3XsQiFfCsSIl9PjM7s=
  Sign *string `json:"sign,omitempty" xml:"sign,omitempty"`
  // The timestamp string used for signing. If a signature key is configured for the event integration, pass a timestamp that matches the signature calculation. You can use a Unix timestamp in milliseconds.
  // 
  // example:
  // 
  // 1798002000000
  Timestamp *string `json:"timestamp,omitempty" xml:"timestamp,omitempty"`
}

func (s EnqueueCustomEventRequest) String() string {
  return dara.Prettify(s)
}

func (s EnqueueCustomEventRequest) GoString() string {
  return s.String()
}

func (s *EnqueueCustomEventRequest) GetBody() *string  {
  return s.Body
}

func (s *EnqueueCustomEventRequest) GetDebug() *bool  {
  return s.Debug
}

func (s *EnqueueCustomEventRequest) GetSign() *string  {
  return s.Sign
}

func (s *EnqueueCustomEventRequest) GetTimestamp() *string  {
  return s.Timestamp
}

func (s *EnqueueCustomEventRequest) SetBody(v string) *EnqueueCustomEventRequest {
  s.Body = &v
  return s
}

func (s *EnqueueCustomEventRequest) SetDebug(v bool) *EnqueueCustomEventRequest {
  s.Debug = &v
  return s
}

func (s *EnqueueCustomEventRequest) SetSign(v string) *EnqueueCustomEventRequest {
  s.Sign = &v
  return s
}

func (s *EnqueueCustomEventRequest) SetTimestamp(v string) *EnqueueCustomEventRequest {
  s.Timestamp = &v
  return s
}

func (s *EnqueueCustomEventRequest) Validate() error {
  return dara.Validate(s)
}

