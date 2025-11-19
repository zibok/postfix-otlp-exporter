# postfix-otlp-exporter

**WARNING! THIS REPOSITORY IS A WORK IN PROGRESS.**

This command exports Postfix metrics in OTLP format.

Currently it exports:

* The mailq size (based upon the `postqueue -j` result)