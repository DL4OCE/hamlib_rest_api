package configui

import (
	"net/http"
)

const openAPISpecJSON = `{
  "openapi": "3.0.3",
  "info": {
    "title": "Hamlib REST API",
    "version": "1.2.0",
    "description": "REST API wrapping Hamlib rigctld and rotctld"
  },
  "servers": [
    { "url": "http://localhost:8080" }
  ],
  "tags": [
    { "name": "API Services", "description": "System info and discovery metadata" },
    { "name": "Configuration & Services", "description": "Instance config persistence and systemd service lifecycle" },
    { "name": "rigctld (TRX)", "description": "Transceiver control and telemetry endpoints" },
    { "name": "rotctld (Rotator)", "description": "Antenna rotator control and telemetry endpoints" }
  ],
  "paths": {
    "/api/v1/devices": {
      "get": {
        "tags": ["API Services"],
        "summary": "List devices and Hamlib versions",
        "responses": { "200": { "description": "Device and version info" } }
      }
    },
    "/api/v1/configui/meta": {
      "get": {
        "tags": ["API Services"],
        "summary": "Get Hamlib models and detected serial devices",
        "responses": { "200": { "description": "Metadata" } }
      }
    },
    "/api/v1/configui/rig": {
      "get": {
        "tags": ["Configuration & Services"],
        "summary": "Get rigctld configuration",
        "responses": { "200": { "description": "Rig config array" } }
      }
    },
    "/api/v1/configui/rig/{id}": {
      "post": {
        "tags": ["Configuration & Services"],
        "summary": "Save single rig instance",
        "parameters": [
          { "name": "id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "id": { "type": "integer", "example": 0 },
                  "model": { "type": "integer", "example": 1 },
                  "device": { "type": "string", "example": "dummy" },
                  "baudrate": { "type": "integer", "example": 19200 },
                  "port": { "type": "integer", "example": 4500 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Saved entry" } }
      },
      "delete": {
        "tags": ["Configuration & Services"],
        "summary": "Delete single rig instance",
        "parameters": [
          { "name": "id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "204": { "description": "Deleted" } }
      }
    },
    "/api/v1/configui/rot": {
      "get": {
        "tags": ["Configuration & Services"],
        "summary": "Get rotctld configuration",
        "responses": { "200": { "description": "Rotator config array" } }
      }
    },
    "/api/v1/configui/rot/{id}": {
      "post": {
        "tags": ["Configuration & Services"],
        "summary": "Save single rotator instance",
        "parameters": [
          { "name": "id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "id": { "type": "integer", "example": 0 },
                  "model": { "type": "integer", "example": 1 },
                  "device": { "type": "string", "example": "dummy" },
                  "baudrate": { "type": "integer", "example": 9600 },
                  "port": { "type": "integer", "example": 4600 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Saved entry" } }
      },
      "delete": {
        "tags": ["Configuration & Services"],
        "summary": "Delete single rotator instance",
        "parameters": [
          { "name": "id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "204": { "description": "Deleted" } }
      }
    },
    "/api/v1/rigs": {
      "get": {
        "tags": ["Configuration & Services"],
        "summary": "List configured rigs and service status",
        "responses": { "200": { "description": "Rigs list" } }
      }
    },
    "/api/v1/rigs/{trx_id}/start-service": {
      "post": {
        "tags": ["Configuration & Services"],
        "summary": "Start rigctld service",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Service started" } }
      }
    },
    "/api/v1/rigs/{trx_id}/stop-service": {
      "post": {
        "tags": ["Configuration & Services"],
        "summary": "Stop rigctld service",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Service stopped" } }
      }
    },
    "/api/v1/rigs/{id}/restart-service": {
      "post": {
        "tags": ["Configuration & Services"],
        "summary": "Restart rigctld service",
        "parameters": [
          { "name": "id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Service restarted" } }
      }
    },
    "/api/v1/rotators": {
      "get": {
        "tags": ["Configuration & Services"],
        "summary": "List configured rotators and service status",
        "responses": { "200": { "description": "Rotators list" } }
      }
    },
    "/api/v1/rotators/{rotator_id}/start-service": {
      "post": {
        "tags": ["Configuration & Services"],
        "summary": "Start rotctld service",
        "parameters": [
          { "name": "rotator_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Service started" } }
      }
    },
    "/api/v1/rotators/{rotator_id}/stop-service": {
      "post": {
        "tags": ["Configuration & Services"],
        "summary": "Stop rotctld service",
        "parameters": [
          { "name": "rotator_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Service stopped" } }
      }
    },
    "/api/v1/rotators/{id}/restart-service": {
      "post": {
        "tags": ["Configuration & Services"],
        "summary": "Restart rotctld service",
        "parameters": [
          { "name": "id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Service restarted" } }
      }
    },
    "/api/v1/rigs/{trx_id}/frequency": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get operating frequency in Hz",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Frequency" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set operating frequency in Hz",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "frequency": { "type": "number", "example": 14074000 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Frequency set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/mode": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get mode and passband",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Mode and passband" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set mode and passband",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "mode": { "type": "string", "example": "USB" },
                  "passband": { "type": "integer", "example": 2400 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Mode set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/split-frequency-mode": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get split TX frequency, mode and passband",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Split frequency and mode" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set split TX frequency, mode and passband",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "tx_frequency": { "type": "integer", "example": 14076000 },
                  "tx_mode": { "type": "string", "example": "USB" },
                  "tx_passband": { "type": "integer", "example": 2400 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Split frequency and mode set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/split-frequency": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get split TX frequency",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Split frequency" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set split TX frequency",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "tx_frequency": { "type": "integer", "example": 14076000 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Split frequency set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/split-modes": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get supported split modes",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Split modes" } }
      }
    },
    "/api/v1/rigs/{trx_id}/split-mode": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get split TX mode and passband",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Split mode" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set split TX mode and passband",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "tx_mode": { "type": "string", "example": "USB" },
                  "tx_passband": { "type": "integer", "example": 2400 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Split mode set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/levels": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get supported levels",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Levels list" } }
      }
    },
    "/api/v1/rigs/{trx_id}/level": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get level value",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } },
          { "name": "name", "in": "query", "required": false, "schema": { "type": "string", "example": "STRENGTH" } }
        ],
        "responses": { "200": { "description": "Level value" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set level value",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "level": { "type": "string", "example": "RFPOWER" },
                  "value": { "type": "number", "example": 0.25 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Level set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/tuning-step": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get tuning step in Hz",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Tuning step" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set tuning step in Hz",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "tuning_step": { "type": "integer", "example": 100 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Tuning step set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/split-vfo": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get split mode and TX VFO",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Split VFO" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set split mode and TX VFO",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "split": { "type": "integer", "example": 1 },
                  "tx_vfo": { "type": "string", "example": "VFOB" }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Split VFO set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/functions": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get supported rig functions",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Functions list" } }
      }
    },
    "/api/v1/rigs/{trx_id}/functions/{function_name}": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get rig function state",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } },
          { "name": "function_name", "in": "path", "required": true, "schema": { "type": "string", "example": "LOCK" } }
        ],
        "responses": { "200": { "description": "Function state" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set rig function state",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } },
          { "name": "function_name", "in": "path", "required": true, "schema": { "type": "string", "example": "LOCK" } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "status": { "type": "integer", "example": 1 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Function set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/parameters": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get supported rig parameters",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Parameters list" } }
      }
    },
    "/api/v1/rigs/{trx_id}/parameters/{parameter_name}": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get rig parameter value",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } },
          { "name": "parameter_name", "in": "path", "required": true, "schema": { "type": "string", "example": "APO" } }
        ],
        "responses": { "200": { "description": "Parameter value" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set rig parameter value",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } },
          { "name": "parameter_name", "in": "path", "required": true, "schema": { "type": "string", "example": "APO" } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "value": { "type": "number", "example": 1 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Parameter set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/scan/functions": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get supported scan functions",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Scan functions" } }
      }
    },
    "/api/v1/rigs/{trx_id}/scan": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get scan status",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Scan status" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Start or stop scan",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "mem_or_vfo_operation": { "type": "string", "example": "STOP" }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Scan updated" } }
      }
    },
    "/api/v1/rigs/{trx_id}/repeater-shift": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get repeater shift",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Repeater shift" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set repeater shift",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "shift_direction": { "type": "string", "example": "+" }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Repeater shift set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/repeater-offset": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get repeater offset in Hz",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Repeater offset" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set repeater offset in Hz",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "repeater_offset_hz": { "type": "integer", "example": 600000 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Repeater offset set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/tone-ctcss": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get CTCSS tone in Hz",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "CTCSS tone" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set CTCSS tone in Hz",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "ctcss_tone": { "type": "number", "example": 88.5 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "CTCSS tone set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/tone-dcs": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get DCS tone code",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "DCS tone" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set DCS tone code",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "dcs_tone": { "type": "integer", "example": 23 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "DCS tone set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/vfos": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get supported VFOs",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "VFOs list" } }
      }
    },
    "/api/v1/rigs/{trx_id}/vfo": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get active VFO",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Active VFO" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set active VFO",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "vfo": { "type": "string", "example": "VFOA" }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "VFO set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/ptt": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get PTT state",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "PTT state" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set PTT state",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "ptt": { "type": "integer", "example": 0 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "PTT set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/memory-channel-number": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get memory channel number",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Memory channel" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set memory channel number",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "memory_channel_number": { "type": "integer", "example": 1 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Memory channel set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/channel": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get channel data",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } },
          { "name": "channel_number", "in": "query", "required": false, "schema": { "type": "integer", "example": 0 } },
          { "name": "read_only", "in": "query", "required": false, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Channel data" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set channel data",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "channel_number": { "type": "integer", "example": 1 },
                  "bank_num": { "type": "integer", "example": 0 },
                  "antenna": { "type": "integer", "example": 0 },
                  "frequency": { "type": "number", "example": 145600000 },
                  "mode": { "type": "string", "example": "FM" },
                  "width": { "type": "number", "example": 15000 },
                  "tx_frequency": { "type": "number", "example": 145000000 },
                  "tx_mode": { "type": "string", "example": "FM" },
                  "tx_width": { "type": "number", "example": 15000 },
                  "split": { "type": "integer", "example": 0 },
                  "shift_direction": { "type": "string", "example": "-" },
                  "repeater_offset_hz": { "type": "integer", "example": 600000 },
                  "tuning_step": { "type": "integer", "example": 12500 },
                  "rit_hz": { "type": "integer", "example": 0 },
                  "xit_hz": { "type": "integer", "example": 0 },
                  "funcs": { "type": "integer", "example": 0 },
                  "ctcss_tone": { "type": "number", "example": 88.5 },
                  "ctcss_sql": { "type": "number", "example": 0 },
                  "dcs_code": { "type": "integer", "example": 0 },
                  "dcs_sql": { "type": "integer", "example": 0 },
                  "scan_group": { "type": "integer", "example": 0 },
                  "flags": { "type": "integer", "example": 0 },
                  "channel_desc": { "type": "string", "example": "CH1" }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Channel set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/info": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get TRX info",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "TRX info" } }
      }
    },
    "/api/v1/rigs/{trx_id}/rit": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get RIT offset in Hz",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "RIT offset" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set RIT offset in Hz",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "rit_hz": { "type": "integer", "example": 0 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "RIT set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/xit": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get XIT offset in Hz",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "XIT offset" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set XIT offset in Hz",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "xit_hz": { "type": "integer", "example": 0 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "XIT set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/antenna": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get active antenna",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } },
          { "name": "antenna_number", "in": "query", "required": false, "schema": { "type": "integer", "example": 1 } }
        ],
        "responses": { "200": { "description": "Antenna" } }
      },
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Set active antenna",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "antenna_number": { "type": "integer", "example": 1 },
                  "antenna_option": { "type": "integer", "example": 0 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Antenna set" } }
      }
    },
    "/api/v1/rigs/{trx_id}/raw": {
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Send raw rigctld command",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "raw_command": { "type": "string", "example": "f" }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Raw response" } }
      }
    },
    "/api/v1/rigs/{trx_id}/raw-rx": {
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Send raw rigctld command and read RX response",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "raw_command": { "type": "string", "example": "f" },
                  "raw_reply": { "type": "string", "example": "16" }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Raw RX response" } }
      }
    },
    "/api/v1/rigs/{trx_id}/power-to-factor": {
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Convert mW to power factor",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "power_mW": { "type": "string", "example": "5000" },
                  "frequency": { "type": "string", "example": "14074000" },
                  "mode": { "type": "string", "example": "USB" }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Power factor" } }
      }
    },
    "/api/v1/rigs/{trx_id}/power-to-mw": {
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Convert power factor to mW",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "power_factor": { "type": "string", "example": "0.5" },
                  "frequency": { "type": "string", "example": "14074000" },
                  "mode": { "type": "string", "example": "USB" }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Power in mW" } }
      }
    },
    "/api/v1/rigs/{trx_id}/capabilities": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get rig capabilities dump",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Capabilities" } }
      }
    },
    "/api/v1/rigs/{trx_id}/configuration": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Get rig backend configuration",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Configuration" } }
      }
    },
    "/api/v1/rigs/{trx_id}/morse": {
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Send CW Morse text",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "morse_text": { "type": "string", "example": "CQ DL4OCE" }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Morse sent" } }
      }
    },
    "/api/v1/rigs/{trx_id}/morse/stop": {
      "post": {
        "tags": ["rigctld (TRX)"],
        "summary": "Stop CW Morse transmission",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Morse stopped" } }
      }
    },
    "/api/v1/rigs/{trx_id}/morse/wait": {
      "get": {
        "tags": ["rigctld (TRX)"],
        "summary": "Wait until CW Morse buffer finishes",
        "parameters": [
          { "name": "trx_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Morse finished" } }
      }
    },
    "/api/v1/rotators/{rotator_id}/command": {
      "post": {
        "tags": ["rotctld (Rotator)"],
        "summary": "Send raw rotctld command",
        "parameters": [
          { "name": "rotator_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "command": { "type": "string", "example": "p" }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Raw response" } }
      }
    },
    "/api/v1/rotators/{rotator_id}/position": {
      "get": {
        "tags": ["rotctld (Rotator)"],
        "summary": "Get rotator azimuth and elevation",
        "parameters": [
          { "name": "rotator_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Position" } }
      },
      "post": {
        "tags": ["rotctld (Rotator)"],
        "summary": "Set rotator azimuth and elevation",
        "parameters": [
          { "name": "rotator_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "azimuth": { "type": "number", "example": 180 },
                  "elevation": { "type": "number", "example": 15 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Position set" } }
      }
    },
    "/api/v1/rotators/{rotator_id}/park": {
      "post": {
        "tags": ["rotctld (Rotator)"],
        "summary": "Park rotator",
        "parameters": [
          { "name": "rotator_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Parked" } }
      }
    },
    "/api/v1/rotators/{rotator_id}/stop": {
      "post": {
        "tags": ["rotctld (Rotator)"],
        "summary": "Stop rotator movement",
        "parameters": [
          { "name": "rotator_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Stopped" } }
      }
    },
    "/api/v1/rotators/{rotator_id}/move": {
      "post": {
        "tags": ["rotctld (Rotator)"],
        "summary": "Move rotator in direction and speed",
        "parameters": [
          { "name": "rotator_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "direction": { "type": "string", "example": "LEFT" },
                  "speed": { "type": "integer", "example": 50 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Move started" } }
      }
    },
    "/api/v1/rotators/{rotator_id}/reset": {
      "post": {
        "tags": ["rotctld (Rotator)"],
        "summary": "Reset rotator",
        "parameters": [
          { "name": "rotator_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Reset done" } }
      }
    },
    "/api/v1/rotators/{rotator_id}/info": {
      "get": {
        "tags": ["rotctld (Rotator)"],
        "summary": "Get rotator info",
        "parameters": [
          { "name": "rotator_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Rotator info" } }
      }
    },
    "/api/v1/rotators/{rotator_id}/status": {
      "get": {
        "tags": ["rotctld (Rotator)"],
        "summary": "Get rotator status",
        "parameters": [
          { "name": "rotator_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Rotator status" } }
      }
    },
    "/api/v1/rotators/{rotator_id}/state": {
      "get": {
        "tags": ["rotctld (Rotator)"],
        "summary": "Get rotator state",
        "parameters": [
          { "name": "rotator_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Rotator state" } }
      }
    },
    "/api/v1/rotators/{rotator_id}/capabilities": {
      "get": {
        "tags": ["rotctld (Rotator)"],
        "summary": "Get rotator capabilities",
        "parameters": [
          { "name": "rotator_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } }
        ],
        "responses": { "200": { "description": "Rotator capabilities" } }
      }
    },
    "/api/v1/rotators/{rotator_id}/levels/{level_name}": {
      "get": {
        "tags": ["rotctld (Rotator)"],
        "summary": "Get rotator level",
        "parameters": [
          { "name": "rotator_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } },
          { "name": "level_name", "in": "path", "required": true, "schema": { "type": "string", "example": "SPEED" } }
        ],
        "responses": { "200": { "description": "Rotator level" } }
      },
      "post": {
        "tags": ["rotctld (Rotator)"],
        "summary": "Set rotator level",
        "parameters": [
          { "name": "rotator_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } },
          { "name": "level_name", "in": "path", "required": true, "schema": { "type": "string", "example": "SPEED" } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "value": { "type": "number", "example": 2 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Rotator level set" } }
      }
    },
    "/api/v1/rotators/{rotator_id}/functions/{function_name}": {
      "get": {
        "tags": ["rotctld (Rotator)"],
        "summary": "Get rotator function state",
        "parameters": [
          { "name": "rotator_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } },
          { "name": "function_name", "in": "path", "required": true, "schema": { "type": "string", "example": "TIMEOUT" } }
        ],
        "responses": { "200": { "description": "Rotator function state" } }
      },
      "post": {
        "tags": ["rotctld (Rotator)"],
        "summary": "Set rotator function state",
        "parameters": [
          { "name": "rotator_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } },
          { "name": "function_name", "in": "path", "required": true, "schema": { "type": "string", "example": "TIMEOUT" } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "status": { "type": "integer", "example": 1 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Rotator function set" } }
      }
    },
    "/api/v1/rotators/{rotator_id}/parameters/{parameter_name}": {
      "get": {
        "tags": ["rotctld (Rotator)"],
        "summary": "Get rotator parameter value",
        "parameters": [
          { "name": "rotator_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } },
          { "name": "parameter_name", "in": "path", "required": true, "schema": { "type": "string", "example": "MGP" } }
        ],
        "responses": { "200": { "description": "Rotator parameter" } }
      },
      "post": {
        "tags": ["rotctld (Rotator)"],
        "summary": "Set rotator parameter value",
        "parameters": [
          { "name": "rotator_id", "in": "path", "required": true, "schema": { "type": "integer", "example": 0 } },
          { "name": "parameter_name", "in": "path", "required": true, "schema": { "type": "string", "example": "MGP" } }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "type": "object",
                "properties": {
                  "value": { "type": "number", "example": 0.5 }
                }
              }
            }
          }
        },
        "responses": { "200": { "description": "Rotator parameter set" } }
      }
    }
  }
}`

const apiTesterHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<title>Hamlib REST API Tester & OpenAPI</title>
<style>
  body { font-family: sans-serif; max-width: 1080px; margin: 32px auto; padding: 0 16px; background: #f5f5f5; color: #2d3748; }
  h1 { display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 10px; }
  .nav-tags { display: flex; gap: 8px; flex-wrap: wrap; margin-bottom: 18px; }
  .nav-tags a { background: #e2e8f0; color: #2d3748; padding: 6px 12px; border-radius: 6px; font-weight: 600; font-size: 0.85rem; text-decoration: none; }
  .nav-tags a:hover { background: #cbd5e0; }
  .group-title { margin: 26px 0 12px 0; padding-bottom: 6px; border-bottom: 2px solid #cbd5e0; color: #1a202c; font-size: 1.2rem; }
  .ep { background: white; border-radius: 8px; padding: 14px 16px; margin-bottom: 10px; box-shadow: 0 2px 4px rgba(0,0,0,0.06); }
  .ep-head { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
  .method { font-family: monospace; font-weight: bold; padding: 3px 8px; border-radius: 4px; color: white; font-size: 0.8rem; }
  .GET { background: #3182ce; }
  .POST { background: #2f855a; }
  .DELETE { background: #c53030; }
  code.path { font-family: monospace; font-weight: 600; }
  .controls { margin-top: 10px; display: flex; gap: 8px; flex-wrap: wrap; align-items: center; }
  input, textarea { font-family: monospace; font-size: 0.85rem; padding: 6px 8px; border: 1px solid #cbd5e0; border-radius: 4px; }
  textarea { width: 100%; height: 95px; margin-top: 8px; box-sizing: border-box; }
  button { padding: 6px 12px; border: none; border-radius: 4px; background: #4a5568; color: white; font-weight: bold; cursor: pointer; }
  button:hover { background: #2d3748; }
  pre { background: #1a202c; color: #e2e8f0; padding: 10px; border-radius: 6px; overflow-x: auto; font-size: 0.82rem; margin-top: 8px; max-height: 260px; }
  a.top-link { color: #2b6cb0; text-decoration: none; font-size: 0.9rem; }
</style>
</head>
<body>
  <h1>
    <span>Hamlib REST API Tester</span>
    <span><a class="top-link" href="/gui/">← Back to GUI</a> · <a class="top-link" href="/api/v1/openapi.json">openapi.json</a></span>
  </h1>
  <div id="nav-tags" class="nav-tags"></div>
  <div id="endpoints"></div>
  <script>
    function buildSampleBody(op) {
      if (!op.requestBody) return '';
      var schema = op.requestBody.content &&
                   op.requestBody.content['application/json'] &&
                   op.requestBody.content['application/json'].schema;
      var props = (schema && schema.properties) || {};
      var sample = {};
      Object.keys(props).forEach(function(k) {
        sample[k] = props[k].example !== undefined ? props[k].example : '';
      });
      return JSON.stringify(sample, null, 2);
    }

    function tagAnchorId(tagName) {
      return 'tag-' + tagName.toLowerCase().replace(/[^a-z0-9]+/g, '-');
    }

    fetch('/api/v1/openapi.json')
      .then(function(r) { return r.json(); })
      .then(function(spec) {
        var nav = document.getElementById('nav-tags');
        var container = document.getElementById('endpoints');
        var grouped = {};
        var orderedTags = (spec.tags || []).map(function(t) { return t.name; });

        Object.entries(spec.paths || {}).forEach(function(entry) {
          var path = entry[0];
          var methods = entry[1];
          Object.entries(methods).forEach(function(mEntry) {
            var method = mEntry[0];
            var op = mEntry[1];
            var tag = (op.tags && op.tags[0]) || 'General';
            if (orderedTags.indexOf(tag) === -1) orderedTags.push(tag);
            if (!grouped[tag]) grouped[tag] = [];
            grouped[tag].push({ path: path, method: method.toUpperCase(), op: op });
          });
        });

        orderedTags.forEach(function(tag) {
          var list = grouped[tag];
          if (!list || !list.length) return;

          var anchor = tagAnchorId(tag);
          var pill = document.createElement('a');
          pill.href = '#' + anchor;
          pill.textContent = tag + ' (' + list.length + ')';
          nav.appendChild(pill);

          var heading = document.createElement('h2');
          heading.id = anchor;
          heading.className = 'group-title';
          heading.textContent = tag;
          container.appendChild(heading);

          list.forEach(function(item) {
            var path = item.path;
            var m = item.method;
            var op = item.op;
            var pathParams = (op.parameters || []).filter(function(p) { return p.in === 'path'; });
            var queryParams = (op.parameters || []).filter(function(p) { return p.in === 'query'; });
            var hasBody = Boolean(op.requestBody);
            var sampleJson = buildSampleBody(op);

            var pathHtml = pathParams.map(function(pp) {
              var ex = pp.schema && pp.schema.example !== undefined ? pp.schema.example : '';
              var isNum = pp.schema && pp.schema.type === 'integer';
              return '<label>' + pp.name + ': <input type="' + (isNum ? 'number' : 'text') + '" class="pp-in" data-pp="' + pp.name + '" value="' + ex + '" style="width:' + (isNum ? '75px' : '130px') + ';"></label>';
            }).join(' ');

            var queryHtml = queryParams.map(function(qp) {
              var ex = qp.schema && qp.schema.example !== undefined ? qp.schema.example : '';
              return '<label>' + qp.name + ': <input type="text" class="qp-in" data-qp="' + qp.name + '" value="' + ex + '" style="width:120px;"></label>';
            }).join(' ');

            var card = document.createElement('div');
            card.className = 'ep';
            card.innerHTML =
              '<div class="ep-head">' +
                '<span class="method ' + m + '">' + m + '</span>' +
                '<code class="path">' + path + '</code>' +
                '<span>' + (op.summary || '') + '</span>' +
              '</div>' +
              '<div class="controls">' +
                pathHtml +
                queryHtml +
                '<button onclick="runReq(this, \'' + m + '\', \'' + path + '\', ' + hasBody + ')">Send Request</button>' +
              '</div>' +
              (hasBody ? '<textarea class="body-in">' + sampleJson + '</textarea>' : '') +
              '<pre class="out" style="display:none;"></pre>';
            container.appendChild(card);
          });
        });
      });

    async function runReq(btn, method, pathTemplate, hasBody) {
      var card = btn.closest('.ep');
      var out = card.querySelector('.out');
      var ppInputs = card.querySelectorAll('.pp-in');
      var qpInputs = card.querySelectorAll('.qp-in');
      var bodyInput = card.querySelector('.body-in');
      var url = pathTemplate;
      ppInputs.forEach(function(inp) {
        url = url.replace('{' + inp.dataset.pp + '}', encodeURIComponent(inp.value));
      });
      var params = new URLSearchParams();
      qpInputs.forEach(function(inp) {
        if (inp.value !== '') {
          params.set(inp.dataset.qp, inp.value);
        }
      });
      var qs = params.toString();
      if (qs) {
        url += (url.indexOf('?') === -1 ? '?' : '&') + qs;
      }
      var opts = { method: method, headers: {} };
      if (hasBody && bodyInput) {
        opts.headers['Content-Type'] = 'application/json';
        opts.body = bodyInput.value;
      }
      out.style.display = 'block';
      out.textContent = 'Loading...';
      try {
        var res = await fetch(url, opts);
        var txt = await res.text();
        out.textContent = 'HTTP ' + res.status + '\n' + txt;
      } catch (e) {
        out.textContent = 'Error: ' + e.message;
      }
    }
  </script>
</body>
</html>`

func HandleGetOpenAPISpec(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write([]byte(openAPISpecJSON))
}

func HandleServeAPITester(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(apiTesterHTML))
}
