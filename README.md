# Glimpse
Extract this folder into C:\projects\Glimpse. Requires .NET 10 SDK.

Edit Program.cs to select your Monopoly piece and personalize the unsolicited glimpse.

From PowerShell:

```powershell
cd C:\projects\Glimpse
dotnet run
dotnet publish -c Release -r win-x64 --self-contained true -p:PublishSingleFile=true
```

The executable will be in bin\Release\net10.0\win-x64\publish\Glimpse.exe.
No external packages, networking, telemetry, or persistent input storage are implemented. The source has not been compiled in the creation environment because the .NET SDK is unavailable there.
