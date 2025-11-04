# EventAggregator

This project implements a simple event aggregator pattern in Go. An event aggregator allows for decoupled communication between different parts of an application. Components can publish events to the aggregator, and other components can subscribe to events of interest without needing to know about each other directly.

## Features

*   **Publish-Subscribe Pattern:** Decoupled communication between publishers and subscribers.
*   **Multiple Subscribers:** Events can be consumed by multiple subscribers.
*   **Event Filtering:** Subscribers can specify criteria to filter events they are interested in.
*   **Concurrency-Safe:** Implemented with concurrency safety in mind.
*   **Simple API:** Easy to use and integrate into existing projects.

## Getting Started

### Prerequisites

*   Go 1.16 or higher

### Installation
