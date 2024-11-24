# Technical Document: Minimal Battery Management Microservice Requirements

## Objective

Develop a Go-based microservice that:
1. Controls two mock batteries (`battery-a` and `battery-b`) to charge or discharge based on carbon intensity goals.
2. Tracks and enforces the **State of Charge (SoC)** for each battery.

---

## Functional Requirements

### 1. State of Charge (SoC) Management

- Each battery has a maximum capacity of **100 MWh** (SoC = 100%) and a minimum capacity of **0 MWh** (SoC = 0%).
- Batteries charge or discharge at a fixed rate of **50 MW per hour**:
  - **2 hours to go from 0% to 100%.**
  - Adjust SoC dynamically to ensure it never exceeds bounds (0%–100%).

### 2. Carbon Intensity Goals

- Use the **National Grid Carbon Intensity API** to fetch real-time carbon intensity data.
- Behavior:
  - **Low Carbon Intensity**: Charge the batteries.
  - **High Carbon Intensity**: Discharge the batteries.
- Poll the API every **30 minutes** to adjust behavior.

### 3. Mock Battery Interface

- Simulate battery behavior by controlling charge or discharge rates.
- Log all actions to stdout.

---

## Technical Requirements

### 1. Architecture

- **State Management**:
  - Maintain real-time SoC for each battery in memory.
  - Use a background process (e.g., a goroutine) for continuous SoC updates.
- **API Integration**:
  - Poll the National Grid API at fixed intervals for carbon intensity data.

### 2. Deliverables

- A binary executable that:
  - Starts the service and logs all actions.
  - Includes a `README.md` with setup and execution instructions.

---
