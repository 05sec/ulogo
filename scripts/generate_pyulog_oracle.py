#!/usr/bin/env python3
"""Generate parser oracle summaries from real PX4/pyulog output."""

from __future__ import annotations

import argparse
import hashlib
import json
import struct
from pathlib import Path
from typing import Any

import numpy as np
from pyulog import ULog


SAMPLE_FILES = [
    "sample.ulg",
    "sample_appended.ulg",
    "sample_appended_multiple.ulg",
    "sample_log_small.ulg",
    "sample_logging_tagged_and_default_params.ulg",
    "sample_px4_events.ulg",
]


PACK_TYPES = {
    "int8_t": "b",
    "uint8_t": "B",
    "int16_t": "h",
    "uint16_t": "H",
    "int32_t": "i",
    "uint32_t": "I",
    "int64_t": "q",
    "uint64_t": "Q",
    "float": "f",
    "double": "d",
    "bool": "?",
    "char": "B",
}


def canonical_value_type(type_name: str) -> str:
    if "[" in type_name:
        return type_name.split("[", 1)[0] + "[]"
    return type_name


def parameter_type(value: Any) -> str:
    if isinstance(value, np.generic):
        value = value.item()
    if isinstance(value, float):
        return "float"
    if isinstance(value, bool):
        return "bool"
    if isinstance(value, int):
        # PX4 parameter messages use int32_t for integer parameters.
        return "int32_t"
    return type(value).__name__


def value_summary(value: Any, type_name: str | None = None) -> dict[str, Any]:
    if isinstance(value, np.generic):
        value = value.item()
    if type_name and type_name.startswith("char["):
        return {
            "type": canonical_value_type(type_name),
            "text": str(value),
        }
    if type_name in PACK_TYPES:
        raw = struct.pack("<" + PACK_TYPES[type_name], value)
        return {
            "type": type_name,
            "length": len(raw),
            "sha256": hashlib.sha256(raw).hexdigest(),
        }
    if isinstance(value, (bytes, bytearray)):
        raw = bytes(value)
        return {
            "type": canonical_value_type(type_name or "bytes"),
            "length": len(raw),
            "sha256": hashlib.sha256(raw).hexdigest(),
        }
    return {
        "type": type_name or parameter_type(value),
        "text": str(value),
    }


def field_bytes(array: np.ndarray) -> bytes:
    # pyulog builds arrays directly from little-endian ULog payloads. Force a
    # stable little-endian byte representation so Go and Python compare values,
    # not host endian details.
    dtype = array.dtype
    if dtype.byteorder == ">" or (dtype.byteorder == "=" and np.dtype(dtype).itemsize > 1):
        dtype = dtype.newbyteorder("<")
        return array.astype(dtype, copy=False).tobytes()
    return array.tobytes()


def format_summary(name: str, fmt: Any) -> dict[str, Any]:
    return {
        "name": name,
        "fields": [
            {"type": field[0], "array_size": field[1], "name": field[2]}
            for field in fmt.fields
        ],
    }


def dataset_summary(dataset: Any) -> dict[str, Any]:
    timestamps = dataset.data["timestamp"]
    fields = []
    for field in dataset.field_data:
        array = dataset.data[field.field_name]
        fields.append(
            {
                "name": field.field_name,
                "type": field.type_str,
                "sha256": hashlib.sha256(field_bytes(array)).hexdigest(),
            }
        )

    return {
        "name": dataset.name,
        "multi_id": dataset.multi_id,
        "msg_id": dataset.msg_id,
        "timestamp_index": dataset.timestamp_idx,
        "message_size": sum(ULog.get_field_size(field.type_str) for field in dataset.field_data),
        "row_count": len(timestamps),
        "first_timestamp": int(timestamps[0]) if len(timestamps) else 0,
        "last_timestamp": int(timestamps[-1]) if len(timestamps) else 0,
        "fields": fields,
    }


def summarize_log(testdata_dir: Path, file_name: str) -> dict[str, Any]:
    ulog = ULog(str(testdata_dir / file_name))

    info = {
        key: value_summary(value, ulog._msg_info_dict_types.get(key))  # pylint: disable=protected-access
        for key, value in sorted(ulog.msg_info_dict.items())
    }
    info_multiple = {}
    for key, value_sets in sorted(ulog.msg_info_multiple_dict.items()):
        value_type = ulog._msg_info_multiple_dict_types.get(key)  # pylint: disable=protected-access
        info_multiple[key] = {
            "sets": [
                [value_summary(value, value_type) for value in values]
                for values in value_sets
            ]
        }

    default_parameters = {}
    for default_type, values in sorted(ulog._default_parameters.items()):  # pylint: disable=protected-access
        default_parameters[str(default_type)] = {
            key: value_summary(value, parameter_type(value))
            for key, value in sorted(values.items())
        }

    tagged_messages = []
    for tag, messages in sorted(ulog.logged_messages_tagged.items()):
        for message in messages:
            tagged_messages.append(
                {
                    "timestamp": message.timestamp,
                    "level": message.log_level,
                    "tag": tag,
                    "message": message.message,
                }
            )

    return {
        "file": file_name,
        "version": ulog._file_version,  # pylint: disable=protected-access
        "start_timestamp": ulog.start_timestamp,
        "last_timestamp": ulog.last_timestamp,
        "file_corruption": ulog.file_corruption,
        "compat_flags": ulog._compat_flags,  # pylint: disable=protected-access
        "incompat_flags": ulog._incompat_flags,  # pylint: disable=protected-access
        "appended_offsets": ulog._appended_offsets,  # pylint: disable=protected-access
        "sync_count": ulog._sync_seq_cnt,  # pylint: disable=protected-access
        "info": info,
        "info_types": dict(sorted(ulog._msg_info_dict_types.items())),  # pylint: disable=protected-access
        "info_multiple": info_multiple,
        "info_multiple_types": dict(sorted(ulog._msg_info_multiple_dict_types.items())),  # pylint: disable=protected-access
        "initial_parameters": {
            key: value_summary(value, parameter_type(value))
            for key, value in sorted(ulog.initial_parameters.items())
        },
        "default_parameters": default_parameters,
        "changed_parameters": [
            {
                "timestamp": timestamp,
                "name": name,
                "value": value_summary(value, parameter_type(value)),
            }
            for timestamp, name, value in ulog.changed_parameters
        ],
        "formats": [
            format_summary(name, fmt)
            for name, fmt in sorted(ulog.message_formats.items())
        ],
        "logged_messages": [
            {
                "timestamp": message.timestamp,
                "level": message.log_level,
                "message": message.message,
            }
            for message in ulog.logged_messages
        ],
        "tagged_logged_messages": tagged_messages,
        "dropouts": [
            {"timestamp": dropout.timestamp, "duration": dropout.duration}
            for dropout in ulog.dropouts
        ],
        "datasets": [
            dataset_summary(dataset)
            for dataset in sorted(ulog.data_list, key=lambda item: (item.name, item.multi_id))
        ],
    }


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--testdata-dir", type=Path, default=Path("testdata/pyulog"))
    parser.add_argument("--output", type=Path, default=Path("testdata/pyulog/oracle_summary.json"))
    args = parser.parse_args()

    summaries = [summarize_log(args.testdata_dir, file_name) for file_name in SAMPLE_FILES]
    args.output.write_text(json.dumps(summaries, indent=2, sort_keys=True) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
