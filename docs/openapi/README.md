# OpenAPI reference

[Open Swagger UI](https://wjdartmouth.github.io/golang-projects/api/) to explore schemas and examples. Pick a service and press **Open API**. To send requests, start Docker Compose at the repository root, expand an operation and choose **Try it out**. The API addresses point to your own computer. Only enter disposable demo credentials. No API server is hosted by GitHub Pages.

If your browser blocks requests to localhost from a public site, serve the explorer on loopback from a clean checkout in a second terminal.

```bash
python -m http.server 8000 --bind 127.0.0.1
```

Open [the local explorer](http://127.0.0.1:8000/api/). The browser loads the pinned Swagger UI distribution from jsDelivr. Integrity hashes in [api/index.html](../../api/index.html) must be updated with the version.

Each service has an independent OpenAPI 3.0.3 document. Open the YAML in an OpenAPI viewer or
import it into an HTTP client. The local server addresses match the [Compose setup](../../README.md#quick-start).
The 53 operations cover the seven health checks and the versioned APIs. Browser demos and CLI commands
are described in the service READMEs.

| API definition | Port | Operations | Try first |
|---|---:|---:|---|
| [Holidays](holidays-api.yaml) | 8080 | 4 | `GET /api/v1/check?date=2026-09-22` |
| [Invoice](invoice-gen.yaml) | 8081 | 4 | `GET /api/v1/invoice/preview` |
| [Postal](postal-api.yaml) | 8082 | 5 | `GET /api/v1/postal/lookup?code=150-0001` |
| [JLPT](jlpt-quiz-api.yaml) | 8083 | 10 | `GET /api/v1/levels` |
| [Kintai](kintai-api.yaml) | 8084 | 17 | `GET /health` |
| [Price tracker](price-tracker.yaml) | 8085 | 9 | `GET /api/v1/products` |
| [Furigana](furigana.yaml) | 8086 | 4 | `GET /api/v1/lookup?word=日本` |

## Start a quiz

```bash
curl -fsS http://localhost:8083/api/v1/quiz/start \
  -H 'Content-Type: application/json' \
  -d '{"level":"N5","kind":"vocab","mode":"kanji_to_meaning","count":5}'
```

For `POST /api/v1/quiz/answer`, copy the returned `session_id` and `first_question.item_id`.
Use the chosen entry's `id` from `first_question.choices` as `choice_id`.
The [quiz guide](../../jlpt-quiz-api/README.md) covers scoring and session expiry.

## Access employee records

Use an admin or manager token configured in [Kintai](../../kintai-api/README.md#configuring-access-and-storage)
to list employees. Set `KINTAI_TOKEN` locally to the selected token.

```bash
curl -fsS http://localhost:8084/api/v1/employees \
  -H "Authorization: Bearer $KINTAI_TOKEN"
```

The local Compose demo allows unauthenticated requests. Keep it on loopback.
Outside demo mode, `/health` is public and the versioned API enforces bearer roles.

## Validate changes

From the repository root in a Python 3.12 virtual environment, run the same checks as CI.

```bash
python -m pip install openapi-spec-validator==0.7.2
python -m openapi_spec_validator docs/openapi/*.yaml
```
