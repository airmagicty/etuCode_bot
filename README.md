# etu-bot v0.2.0

[Русская версия](README-RU.md)

> **Note:** This is an educational project developed as part of a [hackathon](https://hackathon-max.vk.company).

# Table of Contents
- [General](#general)
  - [Purpose of the solution](#purpose-of-the-solution)
  - [Primary user scenarios](#primary-user-scenarios)
  - [Composition and architecture](#composition-and-architecture)
- [License](LICENSE.md)
- [Changelog](CHANGELOG.md)
- [Dependencies](#dependencies)
- [Integrations](#integrations)
- [Data model](#data-model)
- [Network](#network)
- [Building from source](#building-from-source)
- [Starting up](#starting-up)
- [Stopping](#stopping)
- [Configuration](#configuration)
- [Testing](#testing)
  - [Step-by-step guide to test scenarios](#step-by-step-guide-to-test-scenarios)
  - [System behavior examples](#system-behavior-examples)
- [Known issues](#known-issues)
- [Future plans](#future-plans)

# General

## Purpose of the solution
Smart City — development of tools for home management and addressing housing-related matters: chats, service requests to property management companies, and resident notifications.

## Primary user scenarios

- **Resident**: Launch bot > Fill in data > Receive info about their complex (residential cluster) > Create an ad/listing > Send notification
- **Notification System**: Notification received > Replied / Added to ignored tags
- **Service / Maintenance**: Launch bot > Authorize via key > Fill in data > Determine assigned complex (houses) > Create notification for assigned complex
- **HOA / Property Management**: Launch bot > Authorize via key > Fill in data > Determine assigned complex > Create notification for assigned complex

## Composition and architecture
The solution consists of two services which communicate via http:
- Bot Backend
- ML Tag Service

### Bot Backend
Bot backend is a Go application which interacts with MAX BotAPI, implements core user scenarios and stores data in external DBMS.
The bot serves several business domains:
- User interactions: core user scenarios
- Notifications: notifications sending

### ML Tag Service
ML Tag Service is a Python application with built-in classification ML model used to assign tags to notifications.
It implements [tag api](api/openapi.yml).

# Dependencies
- Docker 29+
- PostgreSQL 17+ with PostGIS 3.6.2+

# Integrations
- [MAX BotAPI](https://dev.max.ru/docs-api) as platform
- [DaData](https://dadata.ru) for geocoding

# Data model
Check [db/migrations](db/migrations) to examine the database scheme.

# Network
All communications are run via docker networks, so no ports are open by default (except for development purposes).

# Building from source
Make sure you have installed git and Docker before proceeding
1. Clone repository
```shell
git clone https://github.com/airmagicty/etuCode_bot.git
```
```shell
cd etuCode_bot
```
2. Build bot
```shell
docker compose build
```
> Make sure you have created .env files specified in [docker-compose.yml](docker-compose.yml)

# Starting up
After build, you may want to start the project for development purposes

Simply run
```shell
docker compose up -d
```

# Stopping
Use the following command to stop the service
```shell
docker compose stop
```

# Configuration
Application can be configured via following environment variables:

### General
> `TOKEN`: Max BotAPI token

> `TAG_PARSER_URL`: Url for tag parser service (described in [api](api/openapi.yml))

### PostgreSQL
> `POSTGRES_HOST`: PostgreSQL host

> `POSTGRES_PORT`: PostgreSQL port (default `5432`)

> `POSTGRES_DB`: PostgreSQL database

> `POSTGRES_USER`: PostgreSQL user

> `POSTGRES_PASSWORD`: PostgreSQL password

> `POSTGRES_DISABLE_TLS`: Whether disable TLS for database connection or not (default: `false`, it is not advised to disable tls for any purposes but development)

> `POSTGRES_MIGRATIONS`: Directory with database migrations

### DaData API
> `DADATA_API_KEY`: DaData API key

> `DADATA_API_SECRET`: DaData API secret

# Testing
Since project is MVP, [migrations](db/migrations/000016_create_default_entities.up.sql) contain following entities for testing purposes:
```sql
INSERT INTO organizations (id, name, description)
VALUES (0, 'default', 'default org');

INSERT INTO clusters (id, org_id, name)
VALUES (0, 0, 'default');

INSERT INTO houses (id, addr, location, json_data)
VALUES (0, 'default', ST_SetSRID(ST_MakePoint(0.0, 0.0), 4326), NULL);

INSERT INTO clusters_houses (cluster_id, house_id)
VALUES (0, 0);

INSERT INTO tokens (id, org_id)
VALUES ('00000000-0000-0000-0000-000000000001', 0);
```

## Step-by-step guide to test scenarios
- **Resident**: Launch bot > Enter details > Retrieve cluster (residential complex) info > Create post > Send notification
- **Notification System**: Receive notification > Respond / Add to ignored tags
- **Service Provider**: Launch bot > Authenticate via key > Enter details > Identify cluster (buildings) > Create notification for cluster
- **Residential Complex Organization**: Launch bot > Authenticate via key > Enter details > Identify cluster > Create notification for cluster

## System behavior examples

The bot's interface is in Russian; messages below are translated to English.
Lines starting with `User:` are messages or button presses, `Bot:` are replies, `[...]` are inline buttons.

### 1. Resident onboarding

```text
User:  /start
Bot:   You have started a conversation with the bot
       Welcome to the smart city system. Since you are a new user, please fill in the following data
Bot:   Greetings, Athanas. How should we address you?
       [Keep current]
User:  [Keep current]
Bot:   If you are an organization rather than a resident, you can send your authorization key
       to the chat to confirm your status
       [I am a resident]
User:  [I am a resident]
Bot:   Athanas, welcome to the smart city system. Send your geolocation, use Gosuslugi
       or enter your address manually so that we can connect you to the relevant systems
       [My address (geolocation)] [Address from Gosuslugi]
User:  Saint Petersburg, Nevsky pr., 28
Bot:   Choose your house
       [Saint Petersburg, Nevsky pr., 28]
User:  [Saint Petersburg, Nevsky pr., 28]
Bot:   Your name: Athanas
       Your address: Saint Petersburg, Nevsky pr., 28
       Is everything correct?
       [Yes] [No]
User:  [Yes]
Bot:   You are connected to the system. Congratulations
       [Menu]
```

The address is geocoded via DaData. If nothing is found, the bot answers `No nearby houses found`
and waits for another address. The "Address from Gosuslugi" option is not implemented yet
(`WIP: Will be added later`).

A registered user who sends `/start` again is not asked to register and gets the menu instead:

```text
User:  /start
Bot:   Welcome back!
       [My data] [My residential complex data] [Notification settings]
       [Create ad] [Create request] [View analytics]
```

### 2. Resident: creating an ad

```text
User:  [Menu] > [Create ad]
Bot:   Choose who should receive your request
       [My house] [My residential complex cluster]
User:  [My house]
Bot:   Choose notification type
       [Appeal to residents] [Trade deals] [Other]
User:  [Appeal to residents]
Bot:   Enter the text of your request
User:  Could someone help me carry groceries home, please?
Bot:   Send?
       [Confirm] [Cancel]
User:  [Confirm]
Bot:   Notification sent
       [Menu]
```

Notifications created by residents get the default priority `3` and are tagged automatically.
Menu items that are not implemented yet (`My data`, `Notification settings`,
`View analytics`) reply with `Will be added later`.

### 3. Receiving a notification

```text
Bot:   Forwarded from: Athanas
       Could someone help me carry groceries home, please?

Bot:   Notification received
       Priority: 3 (important)
       Tags: other
       [Ignore tags] [Ignore priority] [Ignore sender]
User:  [Ignore sender]
Bot:   The message author is ignored
```

The original message is forwarded to the recipient, followed by a service message with the priority,
tags and buttons to mute future notifications by tag, priority or sender.
Notifications from organizations carry the tags `service, information`.

### 4. Organization (service / HOA) authorization by key

```text
User:  /start
Bot:   Greetings, Athanas. How should we address you?
       [Keep current]
User:  [Keep current]
Bot:   If you are an organization rather than a resident, you can send your authorization key
       to the chat to confirm your status
       [I am a resident]
User:  token:00000000-0000-0000-0000-000000000001
Bot:   Welcome to the system, default
       [Menu]
```

An invalid key is rejected, and the user can retry or continue as a resident:

```text
Bot:   Your key is invalid. You can try again or use the system as a resident
       [I am a resident]
```

Organization menu:

```text
Bot:   Menu
       [My data] [View analytics] [Create notification] [View requests]
```

### 5. Organization: profile and cluster management

```text
User:  [My data]
Bot:   Information about you:
       Name:
       Status: Active
       Role in organization: employee
       Information about the organization:
       Name: Police
       Description: Main Directorate of the Ministry of Internal Affairs of Russia
                    for Saint Petersburg and the Leningrad Region
       Information about the cluster:
       Name: Police — Kolpinsky District
       Number of houses: 0
       [Change name] [Activate] [Deactivate] [Create cluster] [Back]
User:  [Create cluster]
Bot:   Enter the cluster name
User:  Test cluster
Bot:   Enter the addresses of the cluster houses
       [Send addresses] [Send file with addresses] [Send geolocation] [Back]
```

### 6. Organization: creating a notification for a cluster

```text
User:  [Menu] > [Create notification]
Bot:   Choose request type
       [Create appeal to residents]
User:  [Create appeal to residents]
Bot:   Choose cluster
       [... — Pushkinsky District] [... — Frunzensky District] [... — Tsentralny District]
       [TEST cluster]
User:  [TEST cluster]
Bot:   Enter the text of your request
User:  Dear residents, technical works will be carried out on your street tomorrow.
Bot:   Is everything correct?
       [Confirm] [Cancel]
User:  [Confirm]
Bot:   Specify priority
       [3] [4] [5]
User:  [4]
Bot:   Send?
       [Confirm] [Cancel]
User:  [Confirm]
Bot:   Notification created
       [Menu]
```

The notification is then delivered to all residents of the selected cluster
(see the receiving flow above), except those who ignore its tags, priority or sender.

### 7. Error handling

```text
User:  qdwdq
Bot:   Message not recognized. Try again
       [Menu]
```

```text
Bot:   An unknown error occurred. Try again
```

Free-text input that does not match the current dialog step is answered with
`Message not recognized`. Any button press returns the user to the menu.

### 8. Delivery semantics

- Notifications are delivered to every recipient of the target cluster who has not muted the corresponding tags, priority or sender.
- Delivery is **at-least-once**: in rare cases a user may receive the same notification more than once.
- Failed deliveries are retried until they succeed (no backoff or dead-letter queue yet).

# Known issues
- Currently, user-side and organization-side notifications share the same method `AddNotification`, so organization membership validation has been temporarily removed.
  Additionally, cluster names are non-unique across the system. Since lookups rely on the cluster `name`, multiple clusters sharing the same name lead to UB.
- Since `notifications.user_id` references `user.id`, user cannot be deleted until related notifications are deleted. To be reconsidered.
- Since `github.com/max-messenger/max-bot-api-client-go/v2` does not provide native way to forward message, direct http api call is used.
- Notification delivery architecture ensures at-least-once delivery, which means that notification can be delivered one or more times. Will not be changed.
- Current FSM storage does not support complex data structures, so workarounds were used to imitate them. Will be changed in future versions.
- `maxlib` contains a bug: `c := mcontext.NewContext(context.Background()); ctx = context.WithValue(c, "key", "val")` causes stack overflow. This can be bypassed as follows: `c := mcontext.NewContext(context.Background()); ctx = context.WithValue(c.Context(), "key", "val"); c.SetContext(ctx)`. Will be fixed in future versions.
- MAX uses untrusted Ministry of Digital Development TLS certificates, so `InsecureSkipVerify: true` is used in http clients as a temporary workaround. The aforementioned certificates will be added to project images in future versions.
- Updates coming from the same user are not isolated so can be processed in parallel which may lead to UB. Since `State` object is not thread-safe, data races may occur. Will be fixed in future versions.
- Tag filtration is applied once when `AddNotifyTasks` is called, so if user's preferences are changed afterward the changes will not be applied for notification in processing. Will not be changed.
- `GetBatch` does not lock selected tasks, so they can be processed multiple times if several application instances are running. Will be changed in future versions.
- There is no backoff or dead-letter strategy for notification tasks, so failed tasks will be retried infinitely. Will be fixed in future versions.
- There is no backpressure strategy for updates long-polling, so any network/MAX BotAPI problems are ignored. Will be fixed in future versions.
- There is no rate limiting for outgoing requests to MAX. Will be fixed in future versions.
- Webhooks are not supported. Webhooks support will be added in future versions.
- Every update is handled in a goroutine, but panic handlers are not implemented. Will be fixed in future versions.
- Proper graceful shutdown is not yet implemented, so updates may be dropped on shutdown. Will be fixed in future versions.

# Future plans
- Fix issues mentioned above
- Improvements to error processing
- Extend and release `maxlib` as standalone library
