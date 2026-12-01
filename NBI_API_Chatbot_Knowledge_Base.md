# NBI API Documentation for Chatbot Knowledge Base

## Overview
This document contains authentication, configuration, runtime parameter, and RAN management APIs that can be ingested by a chatbot or RAG system.

---

# 1. Login API

## Endpoint
`POST /authapi/login`

## Curl
```bash
curl -X POST \
  'http://prd1721958113.core.capgemini.com:30007/authapi/login' \
  -H 'accept: */*' \
  -H 'Content-Type: application/json' \
  -d '{
    "userName": "c3VwZXJhZG1pbg==",
    "password": "QWRtaW4xMjMh"
  }'
```

## Notes
- Username and password are Base64 encoded.
- Login response returns an access token required for protected APIs.

---

# 2. Refresh Token API

## Endpoint
`PUT /authapi/refresh`

## Curl
```bash
curl -X PUT \
  'http://prd1721958113.core.capgemini.com:30007/authapi/refresh' \
  -H 'accept: */*' \
  -H 'Content-Type: application/json' \
  -d '{
    "accessToken":""
  }'
```

## Purpose
Refreshes an existing access token.

---

# 3. RAN Status API

## Endpoint
`GET /nbiapi/ran-status`

## Curl
```bash
curl -X GET \
  'http://prd1721958113.core.capgemini.com:30007/nbiapi/ran-status' \
  -H 'accept: application/json' \
  -H 'Authorization: Bearer <TOKEN>'
```

## Sample Response
```json
{
  "RanStatus": [
    {
      "refId": "ref_81618671",
      "ranState": "ONBOARDED",
      "gnbId": "208",
      "gnbName": "GNB-208",
      "connectionStatus": [
        {
          "nodeName": "DU-1",
          "status": "UNKNOWN"
        },
        {
          "nodeName": "CU-1",
          "status": "UNKNOWN"
        }
      ]
    }
  ]
}
```

## Important Fields
| Field | Description |
|---------|---------|
| refId | Unique RAN reference |
| ranState | Current onboard status |
| gnbId | gNB identifier |
| gnbName | gNB name |
| connectionStatus | Node connectivity status |

---

# 4. Update SMO Configuration API

## Endpoint
`POST /nbiapi/edit-config`

## Purpose
Updates DU/CU configuration parameters on an onboarded RAN.

## Key Example
Updates `DlRbs` under VendorNTNConfig.

## Curl
```bash
curl -X POST \
  'http://prd1721958113.core.capgemini.com:30007/nbiapi/edit-config' \
  -H 'Content-Type: application/json' \
  -H 'accept: application/json' \
  -H 'Authorization: Bearer <TOKEN>' \
  -d '{
    "ranInfo": [
      {
        "ranId": "208",
        "node": [
          {
            "nodeId": "ref_81618671_172.19.108.204:830",
            "input": {
              "managedElement": {
                "id": "1",
                "GNBDUFunction": [
                  {
                    "id": "1",
                    "NRCellDU": [
                      {
                        "id": "1",
                        "VendorNTNConfig": {
                          "L2Levers": {
                            "DlRbs": 275
                          }
                        }
                      }
                    ]
                  }
                ]
              }
            }
          }
        ]
      }
    ]
  }'
```

## Response
```json
{
  "requestId": "string"
}
```

## Notes
- Save the returned `requestId`.
- The requestId can be used by Runtime Parameters API.

---

# 5. Runtime Parameters API

## Endpoint
`PATCH /nbiapi/run-time-params`

## Purpose
Applies dynamic configuration updates to cells.

## Payload Structure

```json
{
  "externalId": "testvalue",
  "requestId": "string",
  "resource": [
    {
      "category": "DynamicConfigUpdate",
      "resourceCharacteristic": [
        {
          "name": "DynamicCellConfigUpdate",
          "value": {
            "cellL2LeverParamList": []
          }
        }
      ],
      "@type": "string"
    }
  ]
}
```

## Supported L2 Lever Parameters
- maxDlUeToBeScheduledInSlot
- maxUlUeToBeScheduledInSlot
- dlRbs
- ulRbs
- initDlMcs
- initUlMcs
- maxMimoLayers
- puschMaxMimoLayers

## Response
```json
{
  "resourceId": "string",
  "status": "Success",
  "type": "DynamicCellConfigUpdate",
  "message": "Request accepted"
}
```

---

# 6. Get Configuration API

## Endpoint
`POST /nbiapi/get-config/{ranId}`

### Example
`POST /nbiapi/get-config/208`

## Purpose
Retrieves current configuration from DU/CU nodes.

## Curl
```bash
curl -X POST \
  'http://vl405node54.ran.capgemini.com:30007/nbiapi/get-config/208' \
  -H 'accept: application/json' \
  -H 'Authorization: Bearer <TOKEN>' \
  -H 'Content-Type: application/json'
```

## Configuration Objects Returned

### Managed Element
- Managed Element ID
- Priority Label

### NTN Function
- PLMN Information
- TAC List
- Ephemeris Information
- Time Based Configuration

### GNBDU Function
- gNBDUId
- gNBId
- gNBIdLength

### NRCellDU
- Cell IDs
- ARFCN UL/DL
- Administrative State
- PLMN Information
- TAC Information
- SSB Configuration
- Bandwidth Configuration

### EP_F1U
- Local Address
- Remote Address
- VLAN Information

### EP_F1C
- Local Address
- Remote Address
- VLAN Information

### BWP
- Subcarrier Spacing
- Number Of RBs
- BWP Context
- Cyclic Prefix
- Initial BWP Settings

---

# Chatbot Knowledge Nuggets

## Authentication Flow
1. Login API
2. Receive Access Token
3. Use Bearer Token in NBI APIs
4. Refresh Token when expired

## Configuration Update Flow
1. Call Edit Config API
2. Receive requestId
3. Call Runtime Parameters API using requestId
4. Verify configuration using Get Config API

## RAN Monitoring Flow
1. Call Ran Status API
2. Validate onboarding state
3. Check DU/CU connectivity status
4. Fetch configuration when required

## Common RAN States
- ONBOARDED
- FAILED
- UNKNOWN

## Common Runtime Update Category
`DynamicConfigUpdate`

## Common Runtime Update Type
`DynamicCellConfigUpdate`
