# Ticket Counter

## Description
It can atomic count items grouped by lots preventing the user application to outsell items.

## Building, Testing & Running

### Building
In order of building this application you need to run the docker build command as follows:

```shell
docker buildx build --platform=linux/amd64 -t q2/ticket-counter . 
```

The command above will create a **docker image** using the **_[Dockerfile](/Dockerfile)_** present in this project

Alternatively, you can use the build_image target in the project **_[Makefile](/Makefile)_**
```shell
make build_image
```

### Running locally (In your own machine)
After building the docker image you can run it in your workstation

#### Create a local network to connect your containers
```shell
docker network create --driver bridge local-network
```

#### Run the Redis container along with the application
```shell
docker run --name some-redis -it -p 6379:6379 --network local-network -d redis:latest
docker run --name ticket-counter -it -e 'REDIS_HOST=some-redis' -e 'REDIS_PORT=6379' -e 'REDIS_CLUSTER=false' -p8080:8080 --network local-network -d q2/ticket-counter
```
#### See the application log
```shell
docker logs --tail 100 -f ticket-counter
```
>>After you run all the commands above you will be able of accessing your application at port 8080


## The API
> It provides an **RESTful** API to place orders and control the statuses of the lots.

##### The description of the endpoints can be found at the **[endpoints](/app/api/endpoints.go)** file


### POST /v1/lots/load
Use this **Endpoint** in order of creating a lot of items. 


#### The table below shows the **_payload_** fields:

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

#### The expected responses are shown below:
                                                                                      
| Status                         | Description                     | message                                     |
|--------------------------------|---------------------------------|---------------------------------------------|
| **200 - OK**                   | The lot was loaded successfully | [Lot information](/app/model/lot_model.go)  |
| **400 - BAD REQUEST**          | Error in struct                 | Theres an Error in the struct               |
| **417 - PRECONDITION FAILED**  | Lot is already loaded           | Lot already exists                          |

To see the request implementation [click here](/app/api/requests/lot_request.go)

### POST /v1/lots/increase
This endpoint can be used to increase the quantity of available items in a lot.

#### The table below shows the **_payload_** fields:

| Field         | Description               | type        | Required | Default |
|---------------|---------------------------|-------------|----------|---------|
| **id**        | Unique identifier for lot | **string**  | yes      | -       |
| **quantity**  | quantity to increase      | **integer** | yes      | -       |

#### The expected responses are shown below:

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

#### The table below shows the expected responses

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

#### The table below shows the expected responses

| Status                        | Description                         | message                                    |
|-------------------------------|-------------------------------------|--------------------------------------------|
| **200 - OK**                  | The quantity was added successfully | [Lot information](/app/model/lot_model.go) |
| **412 - PRECONDITION FAILED** | The requested lot doesn't exists    | The lot doesn't exists                     |

### POST /v1/orders/place
Use this endpoint to place an order

##### Order:
| Field         | Description                   | type        | Required | Default |
|---------------|-------------------------------|-------------|----------|---------|
| **sessionId** | Unique identifier for session | **string**  | yes      | -       |
| **tickets**   | Items belonging to the order  | **Item[]**  | yes      | -       |


##### Item:
| Field        | Description                  | type        | Required | Default |
|--------------|------------------------------|-------------|----------|---------|
| **lotId**    | lot identifier               | **string**  | yes      | -       |
| **quantity** | Section identified           | **integer** | yes      | -       |

#### The table below shows the expected responses

| Status                        | Description                          | message                                             |
|-------------------------------|--------------------------------------|-----------------------------------------------------|
| **200 - OK**                  | The quantity was added successfully  | [HttpOkMap](/app/api/controllers/http_responses.go) |
| **412 - PRECONDITION FAILED** | The requested lot doesn't exists     | The tickets requested are not available             |
| **400 - BAD REQUEST**         | Error in request                     | Theres an Error in the request structure            |

### POST /v1/orders/pay/:id
Use this endpoint to confirm the payment for a previously placed order

| Field         | Description                   | type        | Required | Default |
|---------------|-------------------------------|-------------|----------|---------|
| **id**        | Unique identifier for session | **string**  | yes      | -       |

#### The table below shows the expected responses
| Status                        | Description                          | message                                             |
|-------------------------------|--------------------------------------|-----------------------------------------------------|
| **200 - OK**                  | The order was successfully confirmed | [HttpOkMap](/app/api/controllers/http_responses.go) |
| **412 - PRECONDITION FAILED** | Order doesn't exists                 | The order was not placed or is invalid              |
| **400 - BAD REQUEST**         | Error in request                     | Theres an Error in the request structure            |

### POST /v1/orders/cancel/:id
Use this endpoint to confirm the payment for a previously placed order

| Field         | Description                   | type        | Required | Default |
|---------------|-------------------------------|-------------|----------|---------|
| **id**        | Unique identifier for session | **string**  | yes      | -       |

#### The table below shows the expected responses
| Status                        | Description                          | message                                             |
|-------------------------------|--------------------------------------|-----------------------------------------------------|
| **200 - OK**                  | The order was successfully cancelled | [HttpOkMap](/app/api/controllers/http_responses.go) |
| **412 - PRECONDITION FAILED** | Order doesn't exists                 | The order was not placed or is invalid              |
| **400 - BAD REQUEST**         | Error in request                     | Theres an Error in the request structure            |

