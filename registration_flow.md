# Registration Flow

This service supports two account-entry methods—email/password and Google—and a
separate profile-completion step. User and driver accounts use the same flow;
the driver flow creates the driver record when the driver profile is completed.

## Endpoints

| Method | Endpoint | Purpose | Success |
|---|---|---|---|
| `POST` | `/auth/register/password` | Create a minimal user account using email/password | `201 Created` |
| `POST` | `/auth/register/google` | Create an account, sign in, or link a verified identity | `201 Created` or `200 OK` |
| `POST` | `/auth/register/driver/password` | Create a minimal driver account using email/password | `201 Created` |
| `POST` | `/auth/register/driver/google` | Create, sign in, or link a driver account with Google | `201 Created` or `200 OK` |
| `POST` | `/auth/signin/password` | Sign in with an existing email/password account | `200 OK` |
| `POST` | `/auth/signin/google` | Sign in with an already-linked Google identity | `200 OK` |
| `PATCH` | `/users/me/profile` | Complete a user profile | `200 OK` |
| `PATCH` | `/users/me/driver-profile` | Complete a driver profile and create the driver record | `200 OK` |

## Flow diagrams

### End-to-end user and driver journey

This is the frontend view of the flow: register or sign in, then complete the
profile only if the response says it is incomplete.

```mermaid
flowchart TD
    A([Start]) --> B{New or existing account?}
    B -->|Existing| S{Sign-in method?}
    S -->|Email and password| T["POST /auth/signin/password"]
    S -->|Google| U["POST /auth/signin/google"]
    T --> V["200: JWT access token and user"]
    U --> V
    B -->|New| C{Account type?}
    C -->|User| D{Sign-up method?}
    C -->|Driver| E{Sign-up method?}

    D -->|Email and password| F["POST /auth/register/password"]
    D -->|Google| G["POST /auth/register/google"]
    E -->|Email and password| H["POST /auth/register/driver/password"]
    E -->|Google| I["POST /auth/register/driver/google"]

    F --> J["201: account created<br/>profile_completed = false"]
    H --> J
    G --> K["201: new account<br/>or 200: existing account/link"]
    I --> K

    J --> W{Sign-in method?}
    K --> W
    W -->|Email and password| X["POST /auth/signin/password"]
    W -->|Google| Y["POST /auth/signin/google"]
    X --> Z["200: JWT access token and user"]
    Y --> Z
    V --> AA{profile_completed?}
    Z --> AA
    AA -->|Yes| AB([Profile is complete])
    AA -->|No, user| AC["Collect name, phone, profile URL"]
    AA -->|No, driver| AD["Collect name, phone, profile URL,<br/>license number and expiry"]

    AC --> AE["PATCH /users/me/profile<br/>Authorization: Bearer token"]
    AD --> AF["PATCH /users/me/driver-profile<br/>Authorization: Bearer token"]
    AE --> AG{JWT valid?}
    AF --> AG
    AG -->|No| AH["401: sign in again"]
    AG -->|Yes, valid profile| AB
    AG -->|Duplicate phone/license or invalid data| AI["Show the returned error"]
```

`201 Created` means a new account was created. Google may return `200 OK` when
it finds or links an existing account. The frontend should use the returned
`profile_completed` value to decide whether to show the profile form.

Sign-in returns a 15-minute JWT access token. Send it as
`Authorization: Bearer <access_token>` when calling protected profile routes.
There is no refresh-token endpoint; after expiry, sign in again. Google
sign-in accepts an already-linked Google identity and does not create or link
accounts; use the Google registration endpoint for first-time registration or
linking.

### Google account and linking decisions

```mermaid
flowchart TD
    A["Frontend sends Google ID token"] --> B{"Token valid for<br/>GOOGLE_CLIENT_ID?"}
    B -->|No| C["400: invalid Google token"]
    B -->|Yes| D{"Google email verified?"}
    D -->|No| E["400: unverified Google email"]
    D -->|Yes| F{"Google subject already linked?"}

    F -->|Yes| G["Load the linked account"]
    G --> H{"Requested role matches account?"}
    H -->|No| I["409: role conflict"]
    H -->|Yes| J["200: return existing account"]

    F -->|No| K{"Account exists for this email?"}
    K -->|No| L["Create minimal user and Google identity<br/>in one transaction"]
    L --> M["201: new account<br/>email_verified = true"]

    K -->|Yes| N{"Requested role matches?"}
    N -->|No| I
    N -->|Yes| O{"Local identity exists?"}
    O -->|Yes, is_verified = false| P["409: do not auto-link;<br/>use existing account credentials"]
    O -->|Yes, is_verified = true| Q["Add Google identity and mark<br/>email verified atomically"]
    O -->|No| T{"Password exists and email<br/>is not verified?"}
    T -->|Yes| P
    T -->|No| Q
    Q --> U["200: return existing account"]
```

### What the backend does during account creation

```mermaid
sequenceDiagram
    autonumber
    actor Frontend
    participant Handler
    participant Service
    participant Google as Google token verifier
    participant Repo as User repository
    participant Roles as Role repository
    participant DB as PostgreSQL

    alt Email/password registration
        Frontend->>Handler: POST registration body
        Handler->>Service: Validate and register
        Service->>Service: Normalize email
        Service->>Repo: Find user by email
        Repo->>DB: SELECT user by normalized email
        Service->>Roles: Find requested role
        Roles->>DB: SELECT role by name
        Service->>Service: Hash password
        Service->>Repo: CreateMinimalUserWithIdentity(user, local identity)
        Repo->>DB: BEGIN
        Repo->>DB: INSERT user
        Repo->>DB: INSERT local identity
        alt Both inserts succeed
            Repo->>DB: COMMIT
            Service-->>Handler: User response, profile incomplete
            Handler-->>Frontend: 201 Created
        else Either insert fails
            Repo->>DB: ROLLBACK
            Handler-->>Frontend: 409 conflict or 500 error
        end
    else Google registration/sign-in
        Frontend->>Handler: POST with id_token
        Handler->>Service: RegisterWithGoogle
        Service->>Google: Validate signature, audience and claims
        Google-->>Service: subject, email, email_verified
        Service->>Repo: Look up Google identity and email account
        alt Google identity already linked
            Service->>Repo: Load user and role
            Handler-->>Frontend: 200 OK with existing account
        else New account
            Service->>Roles: Find requested role
            Roles->>DB: SELECT role by name
            Service->>Repo: CreateMinimalUserWithIdentity(user, Google identity)
            Repo->>DB: BEGIN, insert user and identity
            Repo->>DB: COMMIT
            Handler-->>Frontend: 201 Created
        else Existing account is safe to link
            Service->>Repo: AddIdentity(verified Google identity)
            Repo->>DB: BEGIN, mark email verified, insert identity
            Repo->>DB: COMMIT
            Handler-->>Frontend: 200 OK
        else Existing local account is not safe to link
            Handler-->>Frontend: 409 Conflict
        end
    end
```

### Profile completion and driver transaction

```mermaid
sequenceDiagram
    autonumber
    actor Frontend
    participant Middleware as Auth middleware
    participant Handler
    participant Service
    participant Repo as User repository
    participant DB as PostgreSQL

    Frontend->>Middleware: PATCH profile with credentials
    alt Middleware cannot authenticate caller
        Middleware-->>Frontend: 401 Unauthorized
    else Middleware validates caller
        Middleware->>Handler: Set Gin context user_id (uint)
        Handler->>Service: Complete profile for user_id
        alt Regular user profile
            Service->>Repo: UpdateProfile(allowed profile fields)
            Repo->>DB: UPDATE name, phone, profile URL,<br/>profile_completed
            DB-->>Repo: Update result
            Handler-->>Frontend: 200 OK or field conflict
        else Driver profile
            Service->>Repo: UpdateProfileAndCreateDriver(...)
            Repo->>DB: BEGIN
            Repo->>DB: UPDATE profile fields
            Repo->>DB: INSERT driver/license
            alt Driver insert succeeds
                Repo->>DB: COMMIT
                Handler-->>Frontend: 200 OK
            else Phone/license or database error
                Repo->>DB: ROLLBACK profile update and driver insert
                Handler-->>Frontend: 409 Conflict or 500 error
            end
        end
    end
```

## Step 1: Create or access a minimal account

### Email and password

Send an email address and password:

```json
{
  "email": "rider@example.com",
  "password": "a-strong-password"
}
```

Driver password registration uses the same body at
`/auth/register/driver/password`.

The service normalizes the email, checks for an existing account, hashes the
password with bcrypt, assigns the requested role, and creates the user and
`local` authentication identity in one repository transaction. The identity's
provider subject is the normalized email. New local accounts start with
`email_verified: false` and `profile_completed: false`; phone and profile
details are not collected yet.

### Google

Send a Google ID token:

```json
{
  "id_token": "<google-id-token>"
}
```

The Google endpoint uses `GOOGLE_CLIENT_ID` as the expected token audience. The
server validates the token and its claims; an invalid token or an
`email_verified: false` claim is rejected. Configure `GOOGLE_CLIENT_ID` to enable
this flow.

The service then applies these rules:

1. If the Google provider subject is already linked, load and return that
   account (`200 OK`).
2. If the email belongs to an existing account:
   - A matching `local` identity with `is_verified: false` is **not** linked.
     The request receives `409 Conflict`; sign in with the existing account
     before linking Google.
   - A verified local identity may be linked. The existing user is retained,
     the Google identity is added, and the user is marked email-verified
     (`200 OK`).
   - If there is no local identity, linking is allowed only when the account
     has no password or its email is already verified. An existing account
     with a password and an unverified email is rejected.
3. If there is no account for the email, create a minimal user and Google
   identity atomically. The account has no password, is email-verified, and
   has an incomplete profile (`201 Created`).

The driver Google endpoint follows the same rules but assigns the `driver`
role. An account with a different role cannot be silently changed or linked
through the other role's endpoint; it receives a conflict.

## Step 2: Complete the profile

After registration, check the returned `profile_completed` and
`email_verified` fields. A minimal account has `profile_completed: false`; the
client should collect the remaining details and call the matching profile
endpoint.

User profile request:

```json
{
  "first_name": "Riley",
  "last_name": "Example",
  "phone": "1234567890",
  "profile_url": "https://example.com/profile"
}
```

Send this to `PATCH /users/me/profile`.

Driver profile request:

```json
{
  "first_name": "Riley",
  "last_name": "Example",
  "phone": "1234567890",
  "profile_url": "https://example.com/profile",
  "license_no": "LICENSE-123",
  "license_expiry": "2028-12-31T00:00:00Z"
}
```

Send this to `PATCH /users/me/driver-profile`. The license expiry must be in the
future. The repository updates the user profile and inserts the driver record
within one transaction; a duplicate phone or license number rolls back the
entire operation.

Profile updates only change name, phone, profile URL, and completion state.
They do not change email, password, role, or email-verification state.

## Authentication context for profile endpoints

Both `PATCH /users/me/...` routes use built-in JWT middleware. It verifies the
token signature, issuer, and expiry, then sets the authenticated user's ID and
role in Gin context. Requests without a valid bearer token receive `401
Unauthorized`. Configure `JWT_SECRET` to a unique random value of at least 32
bytes. Access tokens expire after 15 minutes; refresh tokens are not currently
issued.

## Response shape and errors

Successful requests use the standard response envelope:

```json
{
  "success": true,
  "data": {
    "id": 42,
    "email": "rider@example.com",
    "email_verified": false,
    "profile_completed": false
  },
  "request_id": ""
}
```

The response includes the account role and profile state. Password hashes and
authentication identities are never included.

Common outcomes:

- `400 Bad Request`: invalid input, invalid Google token, unverified Google
  email, or expired driver license.
- `401 Unauthorized`: profile route called without an authenticated `user_id`.
- `403 Forbidden`: non-driver account calls the driver-profile endpoint.
- `404 Not Found`: authenticated user no longer exists.
- `409 Conflict`: duplicate email/phone/license or a disallowed identity link.
- `500 Internal Server Error`: unexpected persistence/configuration failure.

## Persistence and migration

The repository owns database operations. Creating a minimal account and its
identity is atomic. Linking a Google identity and marking the email verified is
also atomic. Completing a driver profile and inserting its driver row is one
transaction.

Apply [V3__oauth_two_phase_registration.sql](./db/migration/V3__oauth_two_phase_registration.sql)
before using the new flows. It makes passwords nullable, adds profile and
verification state, and creates the driver and authentication-identity schema.
The migration adds a unique index on non-null phone values; resolve any
pre-existing duplicate phone numbers before applying it.

Swagger UI is available at `/swagger/index.html` when the service is running.
