# Physiotherapy Clinic Management System

## 1. Project Overview
This project is a backend system designed to manage operations for a physiotherapy clinic. It handles patient registration, session history, and clinical evolution notes. 

The core innovation is the integration of an LLM (Large Language Model). Instead of forcing the physiotherapist to fill out dozens of form fields, they can simply type or dictate a raw text summary of the session. The system processes this raw, unstructured text and converts it into structured, queryable data (e.g., pain level, main symptoms, procedures performed) for long-term analysis and reporting.

## 2. Macro Architecture
The system follows a service-oriented architecture (SOA) divided into distinct containers to ensure a clear separation of concerns:

*   **Container A (Core Go API):** The central brain of the application. Written in Go for high performance and concurrency, it exposes RESTful endpoints, handles domain business rules, manages database transactions, and orchestrates calls to external services.
*   **Container B (LLM Integration Service):** A specialized, stateless service. Its single responsibility is to receive a prompt and a raw text payload, process it through an LLM, and return a strictly formatted JSON response.
*   **Relational Database:** A robust database (like PostgreSQL) responsible for the persistence of Patients, Sessions, and the structured clinical data.

## 3. Architecture Flow Diagram

```mermaid
sequenceDiagram
    actor Physio as Physiotherapist (Client)
    participant GoAPI as Core Go API (Container A)
    participant DB as Relational Database
    participant LLM as LLM Service (Container B)

    %% Patient Creation Flow
    Physio->>GoAPI: POST /patients (Basic Info)
    GoAPI->>DB: Insert Patient Record
    DB-->>GoAPI: Confirm Insert
    GoAPI-->>Physio: 201 Created (Patient ID)

    %% Session Creation & LLM Processing Flow
    Physio->>GoAPI: POST /sessions (Patient ID, Raw Text Note)
    GoAPI->>LLM: Send Context + Raw Text
    Note over LLM: LLM parses text into structured fields
    LLM-->>GoAPI: Return Structured JSON (Pain Level, Symptoms, etc.)
    GoAPI->>DB: Insert Session (Raw Text + Structured Data)
    DB-->>GoAPI: Confirm Insert
    GoAPI-->>Physio: 201 Created (Session Logged Successfully)
