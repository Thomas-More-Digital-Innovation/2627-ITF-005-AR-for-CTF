---
status: approved
pr: []
depends: [002]
supersedes: []
superseded_by: []
---

# SPEC-009: App Participant Flow

Builds on [SPEC-002](002-api.md) (participant endpoints) and the [Technical Direction](../technical-direction.md) ([Question and answer](../technical-direction.md#question-and-answer), [Offline tolerance](../technical-direction.md#offline-tolerance), [QR payload and print](../technical-direction.md#qr-payload-and-print), [Rate limit](../technical-direction.md#rate-limit)). The app could track QR codes but knew nothing about the API; this spec connects the two for participants.

## Scope / Non-goals

In scope:

- Device ID, API client and booth cache.
- Flags only on codes that belong to the event; tapping a flag opens the question sheet.
- Answer flow with the wrong, rate-limited, unreachable and stale-booth outcomes.
- Obtained flags kept on the device, with a list screen and copy action.

Non-goals:

- Coach / admin screens (next spec).
- Extracting the `BoothDetector` interface. The lookup functions it needs (`scanToken`, `tokenHash`, `boothsIn`) are pure and reused when it is extracted, together with the AR decision from the client.
- Explicit camera-permission flow, torch toggle, server discovery.

## Design

All code lives in the `scan` feature, except the API client, device ID and preferences in `core/`.

| Piece | Decision |
| --- | --- |
| HTTP | `package:http`; `ApiClient` adds `X-Device-ID` and an 8 s timeout. The participant is waiting at the booth, so a failure must come fast |
| API address | `--dart-define=API_URL=…`, default `http://10.0.2.2:8000` (host from the Android emulator). Shortcut until the venue network is decided |
| Plain HTTP | Allowed (`usesCleartextTraffic` on Android, `NSAllowsArbitraryLoads` on iOS), per [Deployment](../technical-direction.md#deployment) |
| Storage | `shared_preferences` (`SharedPreferencesAsync`) for the device ID, the booth list body with its `ETag`, and obtained flags. No database: a few dozen booths and flags |
| Device ID | UUID v4 from `Random.secure()`, no package |
| Token hash | `package:crypto` SHA-256; the app never stores the token, only the API's booth list keyed by `tokenHash` |
| Booth load | At start: send `If-None-Match` when cached; `304` keeps the cache; any failure falls back to the cache and only errors without one |
| Booths in view | `boothsIn(codes, booths)`: parse `arctf://b/<token>`, hash, look up. Other codes get no outline and no flag |
| Question sheet | Modal bottom sheet holding booth and token, so it stays open after the code leaves the frame. A booth solved earlier opens with its flag |
| Answer outcomes | Correct: flag + copy + "submit on CTFd", saved on the device. Wrong: retry message. `429`: countdown from `Retry-After`. Network error or unexpected status: the typed answer stays, retry. `404`: "no longer part of the event", booths reloaded |
| Navigation | `go_router` per the technical direction: `/` scan, `/flags` obtained flags |

## Tests

- Pure: `newDeviceId`, `scanToken`, `tokenHash`, `Booth.listFromJson`, `answerResultFrom`, `boothsIn`.
- `BoothRepository` with `MockClient` and in-memory preferences: fetch and cache, `ETag` revalidation, offline with and without cache, server error.
- `QuestionViewModel` with a fake answer repository: correct (flag saved, reopen is solved), wrong, unreachable, rate-limit countdown (`fake_async`).

## Verification

Against the dev stack (`docker compose -f code/docker-compose.dev.yml up`) with a booth created through `/admin/booths` and its payload shown as a QR code on a screen:

1. `just flutter run debug --dart-define=API_URL=http://<laptop-ip>:8000` on a phone.
2. The flag appears only on the event's code; an unrelated QR code shows nothing.
3. Tap the flag: question sheet; a wrong answer shows the retry message; the fourth attempt within a minute shows the countdown.
4. A correct answer shows the flag; copy works; it is listed under "Your flags" after a restart.
5. Airplane mode after the first start: the flag still appears and the question opens; submitting shows the retry message with the answer kept.
