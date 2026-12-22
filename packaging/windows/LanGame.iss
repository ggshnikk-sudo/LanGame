[Setup]
AppName=LanGame
AppVersion=1.0.0
DefaultDirName={localappdata}\LanGame
DefaultGroupName=LanGame
OutputDir=..\..\dist
OutputBaseFilename=LanGame-Setup-windows-amd64
Compression=lzma
SolidCompression=yes
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible

[Files]
Source: "..\..\dist\langame-windows-amd64.exe"; DestDir: "{app}"; DestName: "LanGame.exe"; Flags: ignoreversion
Source: "..\..\mods\*"; DestDir: "{app}\mods"; Flags: ignoreversion recursesubdirs createallsubdirs

[Icons]
Name: "{group}\LanGame"; Filename: "{app}\LanGame.exe"; WorkingDir: "{app}"
Name: "{autodesktop}\LanGame"; Filename: "{app}\LanGame.exe"; WorkingDir: "{app}"; Tasks: desktopicon

[Tasks]
Name: "desktopicon"; Description: "Create a desktop icon"; GroupDescription: "Additional icons:"

[Run]
Filename: "{app}\LanGame.exe"; Description: "Launch LanGame"; Flags: nowait postinstall skipifsilent
