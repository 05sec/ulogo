# pyulog Test Data

This directory contains the upstream `PX4/pyulog/test` fixture and test-case
snapshot used for compatibility testing.

- Upstream: <https://github.com/PX4/pyulog>
- Reference commit: `4379a77cc6d47b665c1c14d079b3dc890b7805af`
- Upstream license: BSD-3-Clause

The copied files are:

- `__init__.py`
- `sample.ulg`
- `sample_appended.ulg`
- `sample_appended_info.txt`
- `sample_appended_messages.txt`
- `sample_appended_multiple.ulg`
- `sample_appended_multiple_info.txt`
- `sample_appended_multiple_messages.txt`
- `sample_info.txt`
- `sample_log_small.ulg`
- `sample_log_small_messages.txt`
- `sample_logging_tagged_and_default_params.ulg`
- `sample_logging_tagged_and_default_params_messages.txt`
- `sample_messages.txt`
- `sample_px4_events.ulg`
- `sample_px4_events_messages.txt`
- `test_cli.py`
- `test_db.py`
- `test_extract_message.py`
- `test_migration.py`
- `test_px4.py`
- `test_px4_events.py`
- `test_ulog.py`

`oracle_summary.json` is generated locally from real `PX4/pyulog` output by
`scripts/generate_pyulog_oracle.py`. It is intentionally checked in so Go tests
can verify parsed content without requiring Python in normal `go test` runs.
The oracle compares parsed values and dataset field bytes, not CLI formatting.
