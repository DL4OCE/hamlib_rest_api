curl -s http://localhost:8080/api/v1/rigs/1/frequency
curl -s -X POST -H "Content-Type: application/json" -d '{"frequency": 14542500}' http://localhost:8080/api/v1/rigs/1/frequency
curl -s http://localhost:8080/api/v1/rigs/1/frequency
curl -s -X POST -H "Content-Type: application/json" -d '{"frequency": 14550000}' http://localhost:8080/api/v1/rigs/1/frequency
curl -s http://localhost:8080/api/v1/rigs/1/frequency


curl -s http://localhost:8080/api/v1/rigs/0/mode
curl -s -X POST -H "Content-Type: application/json" -d '{"mode": "CW", "passband": 500}' http://localhost:8080/api/v1/rigs/0/mode
curl -s http://localhost:8080/api/v1/rigs/0/mode
curl -s -X POST -H "Content-Type: application/json" -d '{"mode": "FM", "passband": 15000}' http://localhost:8080/api/v1/rigs/0/mode
curl -s http://localhost:8080/api/v1/rigs/0/mode


curl -s http://localhost:8080/api/v1/rigs/0/split-frequency-mode
curl -s -X POST -H "Content-Type: application/json" -d '{"tx_frequency": 14405000, "tx_mode": "CW", "tx_passband": 500}' http://localhost:8080/api/v1/rigs/0/split-frequency-mode
curl -s http://localhost:8080/api/v1/rigs/0/split-frequency-mode
curl -s -X POST -H "Content-Type: application/json" -d '{"tx_frequency": 14525000, "tx_mode": "FM", "tx_passband": 15000}' http://localhost:8080/api/v1/rigs/0/split-frequency-mode
curl -s http://localhost:8080/api/v1/rigs/0/split-frequency-mode


curl -s http://localhost:8080/api/v1/rigs/0/split-frequency
curl -s -X POST -H "Content-Type: application/json" -d '{"tx_frequency": 14425000}' http://localhost:8080/api/v1/rigs/0/split-frequency
curl -s http://localhost:8080/api/v1/rigs/0/split-frequency
curl -s -X POST -H "Content-Type: application/json" -d '{"tx_frequency": 14500000}' http://localhost:8080/api/v1/rigs/0/split-frequency
curl -s http://localhost:8080/api/v1/rigs/0/split-frequency


curl -s http://localhost:8080/api/v1/rigs/0/split-modes
curl -s http://localhost:8080/api/v1/rigs/0/split-mode
curl -s -X POST -H "Content-Type: application/json" -d '{"tx_mode": "FM", "tx_passband": 15000}' http://localhost:8080/api/v1/rigs/0/split-mode
curl -s http://localhost:8080/api/v1/rigs/0/split-mode
curl -s -X POST -H "Content-Type: application/json" -d '{"tx_mode": "CW", "tx_passband": 500}' http://localhost:8080/api/v1/rigs/0/split-mode
curl -s http://localhost:8080/api/v1/rigs/0/split-mode


curl -s http://localhost:8080/api/v1/rigs/0/levels
curl -s "http://localhost:8080/api/v1/rigs/0/level?name=ATT"
curl -s -X POST -H "Content-Type: application/json" -d '{"level": "ATT", "value": 4}' http://localhost:8080/api/v1/rigs/0/level
curl -s "http://localhost:8080/api/v1/rigs/0/level?name=ATT"
curl -s -X POST -H "Content-Type: application/json" -d '{"level": "ATT", "value": 8}' http://localhost:8080/api/v1/rigs/0/level
curl -s "http://localhost:8080/api/v1/rigs/0/level?name=ATT"


curl -s http://localhost:8080/api/v1/rigs/0/tuning-step
curl -s -X POST -H "Content-Type: application/json" -d '{"tuning_step": 100}' http://localhost:8080/api/v1/rigs/0/tuning-step
curl -s http://localhost:8080/api/v1/rigs/0/tuning-step
curl -s -X POST -H "Content-Type: application/json" -d '{"tuning_step": 200}' http://localhost:8080/api/v1/rigs/0/tuning-step
curl -s http://localhost:8080/api/v1/rigs/0/tuning-step


curl -s http://localhost:8080/api/v1/rigs/0/split-vfo
curl -s -X POST -H "Content-Type: application/json" -d '{"split": 1, "tx_vfo": "VFOB"}' http://localhost:8080/api/v1/rigs/0/split-vfo
curl -s http://localhost:8080/api/v1/rigs/0/split-vfo
curl -s -X POST -H "Content-Type: application/json" -d '{"split": 1, "tx_vfo": "VFOA"}' http://localhost:8080/api/v1/rigs/0/split-vfo
curl -s http://localhost:8080/api/v1/rigs/0/split-vfo
curl -s -X POST -H "Content-Type: application/json" -d '{"split": 0, "tx_vfo": "VFOA"}' http://localhost:8080/api/v1/rigs/0/split-vfo
curl -s http://localhost:8080/api/v1/rigs/0/split-vfo


curl -s http://localhost:8080/api/v1/rigs/0/functions
curl -s http://localhost:8080/api/v1/rigs/0/functions/NB
curl -s -X POST -H "Content-Type: application/json" -d '{"status": 1}' http://localhost:8080/api/v1/rigs/0/functions/NB
curl -s http://localhost:8080/api/v1/rigs/0/functions/NB
curl -s -X POST -H "Content-Type: application/json" -d '{"status": 0}' http://localhost:8080/api/v1/rigs/0/functions/NB
curl -s http://localhost:8080/api/v1/rigs/0/functions/NB


curl -s http://localhost:8080/api/v1/rigs/0/parameters
curl -s http://localhost:8080/api/v1/rigs/0/parameters/ANN
curl -s -X POST -H "Content-Type: application/json" -d '{"value": 1}' http://localhost:8080/api/v1/rigs/0/parameters/ANN
curl -s http://localhost:8080/api/v1/rigs/0/parameters/ANN
curl -s -X POST -H "Content-Type: application/json" -d '{"value": 0}' http://localhost:8080/api/v1/rigs/0/parameters/ANN
curl -s http://localhost:8080/api/v1/rigs/0/parameters/ANN


curl -s http://localhost:8080/api/v1/rigs/0/scan/functions
curl -s "http://localhost:8080/api/v1/rigs/0/scan?scan_function=MEM&scan_channel=4"
curl -s -X POST -H "Content-Type: application/json" -d '{"mem_or_vfo_operation": "UP"}' http://localhost:8080/api/v1/rigs/0/scan


curl -s http://localhost:8080/api/v1/rigs/0/repeater-shift
curl -s -X POST -H "Content-Type: application/json" -d '{"shift_direction": "-"}' http://localhost:8080/api/v1/rigs/0/repeater-shift
curl -s http://localhost:8080/api/v1/rigs/0/repeater-shift
curl -s -X POST -H "Content-Type: application/json" -d '{"shift_direction": "+"}' http://localhost:8080/api/v1/rigs/0/repeater-shift
curl -s http://localhost:8080/api/v1/rigs/0/repeater-shift
curl -s -X POST -H "Content-Type: application/json" -d '{"shift_direction": "0"}' http://localhost:8080/api/v1/rigs/0/repeater-shift
curl -s http://localhost:8080/api/v1/rigs/0/repeater-shift


curl -s http://localhost:8080/api/v1/rigs/0/repeater-offset
curl -s -X POST -H "Content-Type: application/json" -d '{"repeater_offset_hz": 600}' http://localhost:8080/api/v1/rigs/0/repeater-offset
curl -s http://localhost:8080/api/v1/rigs/0/repeater-offset
curl -s -X POST -H "Content-Type: application/json" -d '{"repeater_offset_hz": 0}' http://localhost:8080/api/v1/rigs/0/repeater-offset
curl -s http://localhost:8080/api/v1/rigs/0/repeater-offset


curl -s http://localhost:8080/api/v1/rigs/0/tone-ctcss
curl -s -X POST -H "Content-Type: application/json" -d '{"ctcss_tone": 88.5}' http://localhost:8080/api/v1/rigs/0/tone-ctcss
curl -s http://localhost:8080/api/v1/rigs/0/tone-ctcss
curl -s -X POST -H "Content-Type: application/json" -d '{"ctcss_tone": 0}' http://localhost:8080/api/v1/rigs/0/tone-ctcss
curl -s http://localhost:8080/api/v1/rigs/0/tone-ctcss


curl -s http://localhost:8080/api/v1/rigs/0/tone-dcs
curl -s -X POST -H "Content-Type: application/json" -d '{"dcs_tone": 9}' http://localhost:8080/api/v1/rigs/0/tone-dcs
curl -s http://localhost:8080/api/v1/rigs/0/tone-dcs
curl -s -X POST -H "Content-Type: application/json" -d '{"dcs_tone": 0}' http://localhost:8080/api/v1/rigs/0/tone-dcs
curl -s http://localhost:8080/api/v1/rigs/0/tone-dcs


curl -s http://localhost:8080/api/v1/rigs/0/vfos
curl -s http://localhost:8080/api/v1/rigs/0/vfo
curl -s -X POST -H "Content-Type: application/json" -d '{"vfo": "VFOB"}' http://localhost:8080/api/v1/rigs/0/vfo
curl -s http://localhost:8080/api/v1/rigs/0/vfo
curl -s -X POST -H "Content-Type: application/json" -d '{"vfo": "VFOA"}' http://localhost:8080/api/v1/rigs/0/vfo
curl -s http://localhost:8080/api/v1/rigs/0/vfo


curl -s http://localhost:8080/api/v1/rigs/0/ptt
curl -s -X POST -H "Content-Type: application/json" -d '{"ptt": 1}' http://localhost:8080/api/v1/rigs/0/ptt
curl -s http://localhost:8080/api/v1/rigs/0/ptt
curl -s -X POST -H "Content-Type: application/json" -d '{"ptt": 0}' http://localhost:8080/api/v1/rigs/0/ptt
curl -s http://localhost:8080/api/v1/rigs/0/ptt


curl -s http://localhost:8080/api/v1/rigs/0/memory-channel-number
curl -s -X POST -H "Content-Type: application/json" -d '{"memory_channel_number": 4}' http://localhost:8080/api/v1/rigs/0/memory-channel-number
curl -s http://localhost:8080/api/v1/rigs/0/memory-channel-number
curl -s -X POST -H "Content-Type: application/json" -d '{"memory_channel_number": 0}' http://localhost:8080/api/v1/rigs/0/memory-channel-number
curl -s http://localhost:8080/api/v1/rigs/0/memory-channel-number


curl -s "http://localhost:8080/api/v1/rigs/0/channel?channel_number=4&read_only=0"
curl -s -X POST -H "Content-Type: application/json" -d '{"channel_number": 1, "bank_num": 0, "antenna": 1, "frequency": 145500000, "mode": "FM", "width": 15000, "tx_frequency": 145500000, "tx_mode": "FM", "tx_width": 15000, "split": 0, "shift_direction": "+", "repeater_offset_hz": 600000, "tuning_step": 1000, "rit_hz": 0, "xit_hz": 0, "funcs": 0, "ctcss_tone": 88.5, "ctcss_sql": 0, "dcs_code": 0, "dcs_sql": 0, "scan_group": 1, "flags": 0, "channel_desc": "Local Repeater"}' http://localhost:8080/api/v1/rigs/0/channel
curl -s -X POST -H "Content-Type: application/json" -d '{"channel_number": 2, "bank_num": 0, "antenna": 1, "frequency": 433500000, "mode": "FM", "width": 15000, "tx_frequency": 433500000, "tx_mode": "FM", "tx_width": 15000, "split": 0, "shift_direction": "-", "repeater_offset_hz": 7600000, "tuning_step": 1000, "rit_hz": 0, "xit_hz": 0, "funcs": 0, "ctcss_tone": 0, "ctcss_sql": 0, "dcs_code": 23, "dcs_sql": 0, "scan_group": 1, "flags": 0, "channel_desc": "UHF Repeater"}' http://localhost:8080/api/v1/rigs/0/channel
curl -s -X POST -H "Content-Type: application/json" -d '{"channel_number": 3, "bank_num": 1, "antenna": 1, "frequency": 14230000, "mode": "USB", "width": 2400, "tx_frequency": 14230000, "tx_mode": "USB", "tx_width": 2400, "split": 0, "shift_direction": "None", "repeater_offset_hz": 0, "tuning_step": 100, "rit_hz": 0, "xit_hz": 0, "funcs": 0, "ctcss_tone": 0, "ctcss_sql": 0, "dcs_code": 0, "dcs_sql": 0, "scan_group": 2, "flags": 0, "channel_desc": "SSTV Calling"}' http://localhost:8080/api/v1/rigs/0/channel
curl -s -X POST -H "Content-Type: application/json" -d '{"channel_number": 4, "bank_num": 1, "antenna": 1, "frequency": 7074000, "mode": "PKTUSB", "width": 3000, "tx_frequency": 7074000, "tx_mode": "PKTUSB", "tx_width": 3000, "split": 0, "shift_direction": "None", "repeater_offset_hz": 0, "tuning_step": 10, "rit_hz": 0, "xit_hz": 0, "funcs": 0, "ctcss_tone": 0, "ctcss_sql": 0, "dcs_code": 0, "dcs_sql": 0, "scan_group": 2, "flags": 0, "channel_desc": "FT8 40m"}' http://localhost:8080/api/v1/rigs/0/channel
curl -s -X POST -H "Content-Type: application/json" -d '{"channel_number": 5, "bank_num": 2, "antenna": 1, "frequency": 145800000, "mode": "FM", "width": 15000, "tx_frequency": 145800000, "tx_mode": "FM", "tx_width": 15000, "split": 0, "shift_direction": "None", "repeater_offset_hz": 0, "tuning_step": 1000, "rit_hz": 0, "xit_hz": 0, "funcs": 0, "ctcss_tone": 0, "ctcss_sql": 0, "dcs_code": 0, "dcs_sql": 0, "scan_group": 3, "flags": 0, "channel_desc": "ISS Voice"}' http://localhost:8080/api/v1/rigs/0/channel


curl -s http://localhost:8080/api/v1/rigs/0/info


curl -s http://localhost:8080/api/v1/rigs/0/rit
curl -s -X POST -H "Content-Type: application/json" -d '{"rit_hz": 400}' http://localhost:8080/api/v1/rigs/0/rit
curl -s http://localhost:8080/api/v1/rigs/0/rit
curl -s -X POST -H "Content-Type: application/json" -d '{"rit_hz": 0}' http://localhost:8080/api/v1/rigs/0/rit


curl -s http://localhost:8080/api/v1/rigs/0/xit
curl -s -X POST -H "Content-Type: application/json" -d '{"xit_hz": -200}' http://localhost:8080/api/v1/rigs/0/xit
curl -s http://localhost:8080/api/v1/rigs/0/xit
curl -s -X POST -H "Content-Type: application/json" -d '{"xit_hz": 0}' http://localhost:8080/api/v1/rigs/0/xit


curl -s "http://localhost:8080/api/v1/rigs/0/antenna?antenna_number=1"
curl -s -X POST -H "Content-Type: application/json" -d '{"antenna_number": 1, "antenna_option": 2}' http://localhost:8080/api/v1/rigs/0/antenna
curl -s "http://localhost:8080/api/v1/rigs/0/antenna?antenna_number=1"
curl -s "http://localhost:8080/api/v1/rigs/0/antenna?antenna_number=2"
curl -s -X POST -H "Content-Type: application/json" -d '{"antenna_number": 2, "antenna_option": 0}' http://localhost:8080/api/v1/rigs/0/antenna
curl -s "http://localhost:8080/api/v1/rigs/0/antenna?antenna_number=2"


# use with caution and only if you know what you're doing
curl -s -X POST -H "Content-Type: application/json" -d '{"raw_command": "FA;"}' http://localhost:8080/api/v1/rigs/0/raw
curl -s -X POST -H "Content-Type: application/json" -d '{"raw_command": "icom 0xFE;0xFE;0x94;0x03;0xFD"}' http://localhost:8080/api/v1/rigs/0/raw
curl -s -X POST -H "Content-Type: application/json" -d '{"raw_command": "-1 0xFE;0xFE;0x94;0x03;0xFD"}' http://localhost:8080/api/v1/rigs/0/raw
curl -s -X POST -H "Content-Type: application/json" -d '{"raw_command": "14 0xFE;0xFE;0x94;0x03;0xFD"}' http://localhost:8080/api/v1/rigs/0/raw


# use with caution and only if you know what you're doing
curl -s -X POST -H "Content-Type: application/json" -d '{"raw_command": "FA;", "raw_reply": "20"}' http://localhost:8080/api/v1/rigs/0/raw-rx
curl -s -X POST -H "Content-Type: application/json" -d '{"raw_command": "icom 0xFE;0xFE;0x94;0x03;0xFD", "raw_reply": "32"}' http://localhost:8080/api/v1/rigs/0/raw-rx


curl -s http://localhost:8080/api/v1/rigs/0/capabilities


curl -s http://localhost:8080/api/v1/rigs/0/configuration



curl -s -X POST -H "Content-Type: application/json" -d '{"morse_text": "CQ CQ DE TEST"}' http://localhost:8080/api/v1/rigs/0/morse









curl -s http://localhost:8080/api/v1/rotators

curl -s -X POST -H "Content-Type: application/json" -d '{"command": "p"}' http://localhost:8080/api/v1/rotators/0/command

curl -s -X POST http://localhost:8080/api/v1/rotators/0/stop-service
curl -s -X POST http://localhost:8080/api/v1/rotators/0/start-service

