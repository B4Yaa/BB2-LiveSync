Set sh = CreateObject("WScript.Shell")
Set fs = CreateObject("Scripting.FileSystemObject")
exe = fs.BuildPath(fs.GetParentFolderName(WScript.ScriptFullName), "BB2-LiveSync.exe")
sh.Run Chr(34) & exe & Chr(34) & " --preview", 0, False
