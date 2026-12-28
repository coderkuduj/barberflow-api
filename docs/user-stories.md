# User Stories and Acceptance Criteria

Each story maps an actor to a success scenario and at least one denial scenario.

## 1. Platform administrator provisions a tenant

**Actor:** Platform administrator

**Success:** A platform administrator creates a new tenant (barbershop business). The tenant is created in the `active` state, and an audit record is created for the provisioning event.

**Acceptance:**
- Given valid tenant details, a POST to the tenant endpoint returns the created tenant with `active` status.
- Given an attempt by a non-platform actor, the request is rejected with 403.

**Denial:** A shop owner attempts to create a tenant. The request is rejected because tenant creation requires platform administrator privileges.

## 2. Shop owner registers and owns a shop

**Actor:** Shop owner

**Success:** A shop owner registers an account, creates a tenant, and creates a shop tied to that tenant with operating hours. The owner becomes a member of the tenant with the `owner` role and can manage the shop.

**Acceptance:**
- Given valid registration details, owner, tenant, shop, and membership are created transactionally.
- Given a registration that fails midway, owner, tenant, shop, and membership are all rolled back.

**Denial:** A shop owner attempts to register a second owner role in a tenant where they are already a member. The request is rejected to prevent duplicate or conflicting ownership.

## 3. Staff member accepts an invitation

**Actor:** Shop staff (invitee)

**Success:** A shop owner invites a staff member by email. The invitee receives a single-use, expiring invitation token, accepts it, and joins the tenant with a staff role linked to a specific shop.

**Acceptance:**
- Given a valid, unexpired invitation token, acceptance creates the membership and marks the invitation consumed.
- Given an expired token, acceptance is rejected.
- Given a replayed (already consumed) token, acceptance is rejected.
- Given a token scoped to shop A, acceptance cannot grant access to shop B.

**Denial:** An attacker guesses an invitation token. The token is single-use and unguessable; acceptance without a valid token is rejected.

## 4. Customer checks in to a shop queue

**Actor:** Customer

**Success:** A customer checks in to a shop's queue for a service. A queue entry is created with the service's price and duration captured at entry time, and the customer receives a position and status token.

**Acceptance:**
- Given a valid shop and active service, check-in creates one active queue entry and one queue event.
- Given an existing active entry for the same customer, a duplicate check-in is rejected.

**Denial:** A customer attempts to check in to a shop belonging to a different tenant using a foreign shop identifier. The shop is not found for that tenant, so check-in is rejected without leaking shop existence.

## 5. Staff assigns the next customer to a barber

**Actor:** Shop staff

**Success:** A barber calls "next." The system assigns the earliest eligible waiting customer to that barber, marks the entry as called, and publishes a queue event. Only one barber wins a given entry under concurrent calls.

**Acceptance:**
- Given a non-empty queue and an eligible barber, assignment returns exactly one winner.
- Given concurrent assignment calls for the same entry, exactly one succeeds.

**Denial:** A barber who is off-shift or already assigned to an active session attempts to take the next customer. The request is rejected because the barber is ineligible.

## 6. Barber starts and completes a service

**Actor:** Shop staff (barber)

**Success:** A barber starts a called entry, which transitions the entry to `in_progress` and creates a service session. On completion, the session and entry transition to `completed`, the barber is released, and a queue event is published.

**Acceptance:**
- Given a called entry with an eligible barber, start is permitted.
- Given completion, the entry and session are atomically finalized and the barber's capacity is released.
- Given a failure before completion, the transaction rolls back.

**Denial:** A barber attempts to start a service for an entry that is waiting (not called). The request is rejected because the entry must be called first.

## 7. Customer views their own queue position and history

**Actor:** Customer

**Success:** A customer uses a scoped, expiring public status token to view their queue position, estimated wait, and completed service history.

**Acceptance:**
- Given a valid unexpired token, the customer sees their own position and history.
- Given an expired or guessed token, access is rejected.
- Given a token for customer A, customer B's records are not visible.

**Denial:** A customer attempts to view another customer's history using a foreign identifier. The request is denied by tenant-scoped lookup.

## 8. Shop owner manages services and staff

**Actor:** Shop owner

**Success:** A shop owner creates, updates, and deactivates services in their shop's catalog, and manages staff working schedules and availability.

**Acceptance:**
- Given valid service data, the service is created and scoped to the shop.
- Given an invalid price (negative) or zero duration, the service is rejected.

**Denial:** A staff member attempts to deactivate a service. The request is rejected because catalog writes require owner permissions.

## 9. Public viewer estimates wait time

**Actor:** Public queue viewer

**Success:** A public viewer views a shop's public queue status and estimated waiting time without an account.

**Acceptance:**
- Given available barbers, an estimated wait is returned.
- Given no available barbers, the wait is reported as unknown, not zero.

**Denial:** A public viewer attempts to access staff-only queue fields. Those fields are excluded from the public response.
