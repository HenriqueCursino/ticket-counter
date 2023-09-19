# Ticket Counter

## Description
It can atomic count items grouped by lots preventing the user application to outsell items.

## API
> It provides an **RESTful** API to place orders and control the statuses of the lots. 

The description of the endpoints can be found at the **[endpoints](/app/api/endpoints.go)** file

### **POST** /v1/lots/load
Use this **Endpoint** in order of creating a lot of items. 


- #### The table below shows the **_payload_** fields:

| Field         | Description                  | type        | Required | Default |
|---------------|------------------------------|-------------|----------|---------|
| **id**        | Unique identifier for lot    | **string**  | yes      | -       |
| **available** | Available quantity for lot   | **integer** | yes      | -       |
| **eventId**   | Event identifier             | **string**  | yes      | -       |
| **sectionId** | Section identified           | **string**  | yes      | -       |
| **ticketId**  | Ticket identifier            | **string**  | yes      | -       |
| **number**    | lot number                   | **integer** | no       | 0       |
| **reserved**  | the number of reserved items | **integer** | no       | 0       |
| **sold**      | the number of sold items     | **integer** | no       | 0       |

- #### The expected responses are shown below:
                                                                                      
| Status                         | Description                     | message                                     |
|--------------------------------|---------------------------------|---------------------------------------------|
| **200 - OK**                   | The lot was loaded successfully | [Lot information](/app/model/lot_model.go)  |
| **400 - BAD REQUEST**          | Error in struct                 | Theres an Error in the struct               |
| **417 - PRECONDITION FAILED**  | Lot is already loaded           | Lot already exists                          |

To see the request implementation [click here](/app/api/requests/lot_request.go)

### POST /v1/lots/increase
This endpoint can be used to increase the quantity of available items in a lot.

- #### The table below shows the **_payload_** fields:

| Field         | Description               | type        | Required | Default |
|---------------|---------------------------|-------------|----------|---------|
| **id**        | Unique identifier for lot | **string**  | yes      | -       |
| **quantity**  | quantity to increase      | **integer** | yes      | -       |

- #### The expected responses are shown below:

| Status                         | Description                         | message                                      |
|--------------------------------|-------------------------------------|----------------------------------------------|
| **200 - OK**                   | The quantity was added successfully | [Lot information](/app/model/lot_model.go)   |
| **400 - BAD REQUEST**          | Error in request                    | Theres an Error in the request structure     |

To see the request implementation [click here](/app/api/requests/lot_request.go)

### GET /v1/lots/:id
This endpoint returns the **_lot counter_** information. the id parameter is the **lot id**.

#### Path Parameters

| Field         | Description               | type        | Required | Default |
|---------------|---------------------------|-------------|----------|---------|
| **id**        | Unique identifier for lot | **string**  | yes      | -       |

#### The table below shows the expected **_response payload_** information

| Field         | Description                  | type        | 
|---------------|------------------------------|-------------|
| **id**        | Unique identifier for lot    | **string**  |
| **available** | Available quantity for lot   | **integer** | 
| **eventId**   | Event identifier             | **string**  | 
| **sectionId** | Section identified           | **string**  | 
| **ticketId**  | Ticket identifier            | **string**  | 
| **number**    | lot number                   | **integer** | 
| **reserved**  | the number of reserved items | **integer** | 
| **sold**      | the number of sold items     | **integer** | 

### PATCH /v1/lots/open/:id
This endpoint **_opens_** a lot returning its information

- Path Parameters

| Field         | Description               | type        | Required | Default |
|---------------|---------------------------|-------------|----------|---------|
| **id**        | Unique identifier for lot | **string**  | yes      | -       |

- The table below shows the expected **_response payload_** information

| Field         | Description                  | type        | 
|---------------|------------------------------|-------------|
| **id**        | Unique identifier for lot    | **string**  |
| **available** | Available quantity for lot   | **integer** | 
| **eventId**   | Event identifier             | **string**  | 
| **sectionId** | Section identified           | **string**  | 
| **ticketId**  | Ticket identifier            | **string**  | 
| **number**    | lot number                   | **integer** | 
| **reserved**  | the number of reserved items | **integer** | 
| **sold**      | the number of sold items     | **integer** | 

- The table below shows the expected responses



| Status                        | Description                         | message                                    |
|-------------------------------|-------------------------------------|--------------------------------------------|
| **200 - OK**                  | The quantity was added successfully | [Lot information](/app/model/lot_model.go) |
| **412 - PRECONDITION FAILED** | The requested lot doesn't exists    | The lot doesn't exists                     |

### PATCH /v1/lots/close/:id
This endpoint **_opens_** a lot returning its information

- Path Parameters

| Field         | Description               | type        | Required | Default |
|---------------|---------------------------|-------------|----------|---------|
| **id**        | Unique identifier for lot | **string**  | yes      | -       |

- The table below shows the expected **_response payload_** information

| Field         | Description                  | type        | 
|---------------|------------------------------|-------------|
| **id**        | Unique identifier for lot    | **string**  |
| **available** | Available quantity for lot   | **integer** | 
| **eventId**   | Event identifier             | **string**  | 
| **sectionId** | Section identified           | **string**  | 
| **ticketId**  | Ticket identifier            | **string**  | 
| **number**    | lot number                   | **integer** | 
| **reserved**  | the number of reserved items | **integer** | 
| **sold**      | the number of sold items     | **integer** | 

- The table below shows the expected responses

| Status                        | Description                         | message                                    |
|-------------------------------|-------------------------------------|--------------------------------------------|
| **200 - OK**                  | The quantity was added successfully | [Lot information](/app/model/lot_model.go) |
| **412 - PRECONDITION FAILED** | The requested lot doesn't exists    | The lot doesn't exists                     |


## Distributed red lock
> This application uses a distributed red lock algorithm to enforce mutual exclusion to access the counting information