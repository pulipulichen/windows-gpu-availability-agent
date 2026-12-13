# Home Assistant RESTful Integration

This directory documents how to monitor the Windows GPU Availability Agent from Home Assistant using the built-in **RESTful** integration. No custom component or HACS installation is required.

## Agent endpoints

Replace `192.168.100.103` with the Windows machine's LAN address.

- `GET http://192.168.100.103:38080/healthz` — agent process health. A running agent returns `{"status":"running"}`.
- `GET http://192.168.100.103:38080/status` — GPU readiness and adapter details.

A status response contains fields such as:

```json
{
  "status": "missing_gpu",
  "gpuAvailable": false,
  "adapters": [
    {
      "instanceId": "PCI\\VEN_1002&DEV_15BF&...",
      "service": "",
      "started": false,
      "problemCode": 43,
      "ready": false
    }
  ]
}
```

The agent can return HTTP `503` when the GPU is unavailable while still returning the JSON status body. Home Assistant's RESTful integration can read that response body; use `value_json.gpuAvailable` and the other JSON fields to determine GPU state rather than treating the HTTP status code as the GPU state.

## Home Assistant configuration

### 1. Include a REST configuration file

Add this top-level entry to `configuration.yaml`:

```yaml
rest: !include rest.yaml
```

If your configuration already has a top-level `rest:` entry, merge the following list into it instead of adding a second `rest:` key.

### 2. Create `rest.yaml`

Put this in the same directory as `configuration.yaml`:

```yaml
- resource: "http://192.168.100.103:38080/status"
  scan_interval: 30
  timeout: 5
  sensor:
    - name: "VM Steam Windows GPU Status"
      unique_id: windows_gpu_status
      icon: mdi:expansion-card
      value_template: "{{ value_json.status }}"
      json_attributes:
        - gpuAvailable
        - adapters

    - name: "Windows GPU Problem Code"
      unique_id: windows_gpu_problem_code
      value_template: >-
        {{ value_json.adapters[0].problemCode
           if value_json.adapters | count > 0 else 'no_adapter' }}

    - name: "Windows GPU Adapter Count"
      unique_id: windows_gpu_adapter_count
      value_template: "{{ value_json.adapters | count }}"

  binary_sensor:
    - name: "Windows GPU Available"
      unique_id: windows_gpu_available
      device_class: connectivity
      value_template: "{{ value_json.gpuAvailable }}"

    - name: "Windows GPU Adapter Ready"
      unique_id: windows_gpu_adapter_ready
      device_class: connectivity
      value_template: >-
        {{ value_json.adapters
           | selectattr('ready', 'equalto', true)
           | list | count > 0 }}

    - name: "Windows GPU Driver Started"
      unique_id: windows_gpu_driver_started
      device_class: connectivity
      value_template: >-
        {{ value_json.adapters
           | selectattr('started', 'equalto', true)
           | list | count > 0 }}

- resource: "http://192.168.100.103:38080/healthz"
  scan_interval: 30
  timeout: 5
  binary_sensor:
    - name: "Windows GPU Agent Running"
      unique_id: windows_gpu_agent_running
      device_class: connectivity
      value_template: "{{ value_json.status == 'running' }}"
```

The RESTful integration shares each endpoint request across the sensors defined under that resource. The example polls every 30 seconds.

### 3. Resulting entities

Home Assistant creates these entities (entity IDs can be adjusted in the entity settings):

- `sensor.vm_steam_windows_gpu_status` — agent-reported GPU status, such as `ready` or `missing_gpu`. Its attributes include `gpuAvailable` and the full `adapters` array.
- `sensor.windows_gpu_problem_code` — the first adapter's Windows problem code, or `no_adapter` when no adapter is reported.
- `sensor.windows_gpu_adapter_count` — number of adapters reported by the agent.
- `binary_sensor.windows_gpu_available` — whether the agent reports GPU availability.
- `binary_sensor.windows_gpu_adapter_ready` — whether any reported adapter is ready.
- `binary_sensor.windows_gpu_driver_started` — whether any reported adapter's driver service is started.
- `binary_sensor.windows_gpu_agent_running` — whether the agent health endpoint reports `running`.

For binary sensors, `on` means true and `off` means false. An unavailable entity usually indicates that Home Assistant cannot reach the endpoint or did not receive a usable response.

## Validate and reload

On a Docker installation, validate the configuration before reloading. For the Home Assistant container named `ha`:

```bash
docker exec ha python3 -m homeassistant --script check_config --config /config
```

Then call the `rest.reload` action in Home Assistant. A full Home Assistant restart is not required for this REST configuration change.

## Troubleshooting

- Check `http://WINDOWS_IP:38080/healthz` first. If it cannot be reached, check that the agent is running and that Windows Firewall allows TCP port `38080` from the Home Assistant host.
- Check `http://WINDOWS_IP:38080/status` for the JSON GPU report.
- If `binary_sensor.windows_gpu_agent_running` is `on` while `binary_sensor.windows_gpu_available` is `off`, the agent is running but Windows is not reporting an available GPU.
- Inspect the `adapters` attribute on `sensor.vm_steam_windows_gpu_status` for each adapter's `instanceId`, `service`, `started`, `problemCode`, and `ready` values.

See the [Home Assistant RESTful integration documentation](https://www.home-assistant.io/integrations/rest/).
