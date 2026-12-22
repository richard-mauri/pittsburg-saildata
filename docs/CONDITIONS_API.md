# Point conditions for GPS Map

Send one credential-free GET for the selected point. Panning or zooming does not require a lookup. This is a planning aid. Wind is observed at a nearby usable station and tidal current is predicted at a separately selected NOAA station. Neither establishes conditions at the boat.

```sh
url='https://weather.themauris.org/api/conditions?lat=38.017&lon=-121.814'
curl -i --max-time 15 "$url"
curl -i --max-time 15 -H 'Origin: https://gps.themauris.org' "$url"
```

Use these examples after the candidate has been launched with separate approval. Exactly one decimal `lat` from −90 to 90 and one decimal `lon` from −180 to 180 are required. No request body, extra parameters, station overrides, credentials or tokens. Maximum query length is 128 bytes.

### Illustrative response

```json
{
  "observed_wind": {
    "station_id": "W1",
    "station_name": "Example pier",
    "distance_nm": 2.3,
    "source": "NDBC",
    "observed_at": "2026-12-22T19:56:00Z",
    "age_minutes": 4,
    "speed_kt": 14.2,
    "gust_kt": 19.1,
    "from_deg": 265
  },
  "predicted_current": {
    "station_id": "C1",
    "station_name": "Example point",
    "distance_nm": 1.6,
    "predicted_at": "2026-12-22T20:00:00Z",
    "speed_kt": 1.8,
    "phase": "ebb",
    "mean_toward_deg": 278,
    "next_slack": "2026-12-22T22:32:00Z"
  }
}
```

Distances use nautical miles from the selected point. Speeds use knots. Times use UTC with an explicit zone. Display local time as appropriate. Omit unavailable optional fields from the popup. A zero speed, gust or bearing is valid. A missing bearing must never become north.

- **Wind** uses the nearest usable of up to 20 candidates within 75 nautical miles, with the existing 30-minute freshness rule and validated CO-OPS fallback mappings. Age is in whole minutes. Optional `from_deg` gives the direction the wind comes from. Gust is optional.
- **Current** uses the existing automatic scoring for distance, depth, station type and exposure, with a 30 nautical mile cutoff. The selected station may differ from the geometrically closest one. Use the nearest six-minute prediction within three minutes of request time. Speed is the magnitude of the signed major-axis prediction. Positive is flood and negative is ebb, with `slack` for magnitudes at or below 0.05 kt. Optional `mean_toward_deg` is the station's mean direction of flow for that phase, omitted at slack. Optional `next_slack` is a future NOAA event. Never display an event maximum as the present speed.

### HTTP behavior

| Status | Meaning |
| --- | --- |
| 200 | At least one result. The unavailable member is JSON null. |
| 204 | Approved OPTIONS preflight. |
| 400 | Invalid point or request. |
| 403 | Origin or preflight denied. |
| 429 | Busy or rate limited. Honor Retry-After. |
| 503 | Both results are null. Coverage, freshness or upstream availability can cause this. |

For 400, 403 and 429 the JSON body contains an `error` string. Results are not stored by the browser. Allow up to nine seconds for server collection plus network transit. Do not poll after a dismissal.

The same [public read policy as POI](POI_API.md) allows production GPS Map, canonical GPS Map Pages preview origins unless disabled, and originless GET. CORS is a browser policy. No sign-in is required. Only the literal route and GET/OPTIONS qualify. The existing `SAILING_POI_DISABLE_PREVIEWS` emergency switch covers both APIs. Conditions have their own four concurrent admissions and eight requests per second with burst 16. Protected JSON reports and all unrelated routes keep their existing access requirements.
