#!/usr/bin/env bash
# Creates the topics of the events in services/protos (parkly/<service>/v1/events.proto),
# and a dead-letter topic for every service that reads one. A topic that exists is left
# as it is, so changing a setting here doesn't change it there.
#
#   KAFKA_BROKERS=localhost:9092 ./create-topics.sh
#
# It needs Kafka's own kafka-topics.sh, which the apache/kafka image has in /opt/kafka/bin.

set -euo pipefail

BROKERS="${KAFKA_BROKERS:-localhost:9092}"
KAFKA_TOPICS="${KAFKA_TOPICS_BIN:-/opt/kafka/bin/kafka-topics.sh}"
PARTITIONS="${KAFKA_PARTITIONS:-6}"
# Use 3 wherever there are three brokers: with 1, losing the broker loses events.
REPLICATION="${KAFKA_REPLICATION_FACTOR:-1}"

DAY=$((24 * 60 * 60 * 1000))

create() {
  local topic="$1"
  shift

  local configs=()
  for config in "$@"; do
    configs+=(--config "$config")
  done

  if ((REPLICATION >= 3)); then
    configs+=(--config min.insync.replicas=2)
  fi

  "$KAFKA_TOPICS" --bootstrap-server "$BROKERS" --create --if-not-exists \
    --topic "$topic" --partitions "$PARTITIONS" --replication-factor "$REPLICATION" "${configs[@]}"
}

# events <topic> <retention> <consumer>...
#
# <retention> is a number of days, or "compact" to keep the last event of every key for
# good. The consumers are the services that read the topic, by their consumer group.
events() {
  local topic="$1" retention="$2"
  shift 2

  if [[ "$retention" == compact ]]; then
    create "$topic" cleanup.policy=compact
  else
    create "$topic" cleanup.policy=delete "retention.ms=$((retention * DAY))"
  fi

  for consumer in "$@"; do
    create "$topic.$consumer.dlq" cleanup.policy=delete "retention.ms=$((14 * DAY))"
  done
}

events parkly.users           7       parking-operation booking-payment chatting notification
events parkly.listings        compact find-parking booking-payment
events parkly.listing-ratings compact find-parking
events parkly.booking-counts  compact find-parking parking-operation
events parkly.bookings        7       notification
events parkly.chat-messages   1       notification
