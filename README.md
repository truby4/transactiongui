# README

## About

This is small Wails app to parse transaction logs from Apollo or Sandpiper2 powered dispensers.

Logs can be downloaded via USB (Apollo) or serial (Sandpiper2), you can then view them in a table format once loaded in this app.

```txt
Transaction-Datas
 
27134  04/07/25 09:24:28  Side B    Noz 4  
     SeqNr: 1113 Vol:     1420 Am:     2001 UP:   1409 
     Preset Type: 5 Vol Preset:  10000 
     Duration:  44s ReasonEOT: 1 
     MaxFlowRate:   35   Temperature 1335
     VolTot: 10296041  AmTot: 14495173 NbTot 3762
 
27133  04/07/25 09:21:56  Side A    Noz 4  
     SeqNr: 6091 Vol:     2839 Am:     4000 UP:   1409 
     Preset Type: 5 Vol Preset:  10000 
     Duration:  74s ReasonEOT: 1 
     MaxFlowRate:   36   Temperature 1285
     VolTot: 15352066  AmTot: 21526744 NbTot 5957
 ```

## Live Development

To run in live development mode, run `scripts/dev.sh` in the project directory. This will run a Vite development
server that will provide very fast hot reload of your frontend changes.
## Building

To build a redistributable, production mode executable for windows, use `scripts/build.sh`.
