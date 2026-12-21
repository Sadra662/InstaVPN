using System;
using System.IO;
using System.IO.Compression;
using System.Diagnostics;
using System.Reflection;
using System.Collections.Generic;
using System.Security.Cryptography;
using System.Text;
using System.Threading;
using System.Windows.Forms;

[assembly: AssemblyTitle("InstaVPN")]
[assembly: AssemblyProduct("InstaVPN")]
[assembly: AssemblyDescription("InstaVPN for Windows x64 | Independent build based on Arman VPN")]
[assembly: AssemblyCompany("InstaVPN")]
[assembly: AssemblyCopyright("Application based on Arman VPN. See LICENSE.txt in the application folder.")]
[assembly: AssemblyVersion("1.0.24.0")]
[assembly: AssemblyFileVersion("1.0.24.0")]
[assembly: AssemblyInformationalVersion("1.0.24-insta.3")]

internal static class Launcher
{
    static Stream Resource(string name)
    {
        Stream s=Assembly.GetExecutingAssembly().GetManifestResourceStream(name);
        if(s==null) throw new InvalidDataException("Missing package data.");
        return s;
    }

    static string Digest(Stream input)
    {
        using(var hash=SHA256.Create())
            return BitConverter.ToString(hash.ComputeHash(input)).Replace("-","").ToLowerInvariant();
    }

    static string Child(string root,string relative)
    {
        if(relative.Length==0 || Path.IsPathRooted(relative) || relative.IndexOf(':')>=0 ||
           relative.Contains("..") || relative.Contains("\\"))
            throw new InvalidDataException("Invalid package path.");
        var file=Path.GetFullPath(Path.Combine(root,relative.Replace('/','\\')));
        if(!file.StartsWith(root+"\\",StringComparison.OrdinalIgnoreCase))
            throw new InvalidDataException("Invalid package location.");
        return file;
    }

    static void CheckReal(string path)
    {
        if((File.GetAttributes(path)&FileAttributes.ReparsePoint)!=0)
            throw new IOException("Unexpected folder link in the InstaVPN runtime.");
    }

    static Dictionary<string,string> ReadManifest()
    {
        var index=new Dictionary<string,string>(StringComparer.OrdinalIgnoreCase);
        using(var reader=new StreamReader(Resource("files"),Encoding.UTF8))
        {
            string line;
            while((line=reader.ReadLine())!=null)
                index.Add(line.Substring(65),line.Substring(0,64));
        }
        if(!index.ContainsKey("arman-vpn.exe") || !index.ContainsKey("core/arman-vpn-core.exe"))
            throw new InvalidDataException("Incomplete package.");
        return index;
    }

    static void CheckFiles(string dir,Dictionary<string,string> index)
    {
        CheckReal(dir);
        foreach(var entry in index)
        {
            string file=Child(dir,entry.Key);
            for(string parent=Path.GetDirectoryName(file);parent!=dir;parent=Path.GetDirectoryName(parent))
                CheckReal(parent);
            CheckReal(file);
            using(var f=File.OpenRead(file))
                if(Digest(f)!=entry.Value)
                    throw new InvalidDataException("A file did not pass verification: "+entry.Key);
        }
    }

    static string Prepare(string root)
    {
        var index=ReadManifest();
        string tag;
        using(var s=Resource("files")) tag=Digest(s).Substring(0,16);
        Directory.CreateDirectory(root);
        CheckReal(root);
        string dir=Child(root,"app-1.0.24-"+tag);
        using(var guard=new Mutex(false,@"Local\InstaVPN-"+tag))
        {
            try {
                if(!guard.WaitOne(TimeSpan.FromSeconds(60)))
                    throw new TimeoutException("Please wait for the other copy to finish starting.");
            } catch(AbandonedMutexException) {}
            try {
                if(!Directory.Exists(dir))
                {
                    string temp=Child(root,"stage-"+Guid.NewGuid().ToString("N"));
                    Directory.CreateDirectory(temp);
                    CheckReal(temp);
                    using(var s=Resource("payload"))
                    using(var zip=new ZipArchive(s,ZipArchiveMode.Read))
                    {
                        if(zip.Entries.Count!=index.Count)
                            throw new InvalidDataException("Incomplete archive.");
                        foreach(var item in zip.Entries)
                        {
                            if(!index.ContainsKey(item.FullName))
                                throw new InvalidDataException("Unexpected file in package.");
                            string dest=Child(temp,item.FullName);
                            Directory.CreateDirectory(Path.GetDirectoryName(dest));
                            using(var file=new FileStream(dest,FileMode.CreateNew,FileAccess.Write,FileShare.None))
                            using(var input=item.Open()) input.CopyTo(file);
                        }
                    }
                    CheckFiles(temp,index);
                    CheckReal(root);
                    if(Path.GetDirectoryName(temp)!=root || Path.GetDirectoryName(dir)!=root)
                        throw new IOException("Unexpected application directory.");
                    Directory.Move(temp,dir);
                }
                else CheckFiles(dir,index);
            }
            finally { guard.ReleaseMutex(); }
        }
        return dir;
    }

    [STAThread]
    static int Main(string[] args)
    {
        bool verify=args.Length==1 && args[0]=="--verify-only";
        try
        {
            string parent=verify?Environment.CurrentDirectory:
                Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData);
            if(String.IsNullOrEmpty(parent)) throw new IOException("The local application folder is unavailable.");
            string root=Path.GetFullPath(Path.Combine(parent,verify?"InstaVPN-test":"InstaVPN"));
            string dir=Prepare(root);
            if(verify) return 0;
            var user=Child(root,"user-data");
            Directory.CreateDirectory(user);
            CheckReal(user);
            var app=new ProcessStartInfo(Child(dir,"arman-vpn.exe"));
            app.WorkingDirectory=dir;
            app.UseShellExecute=false;
            app.Arguments="\"--data-dir="+user+"\"";
            using(var process=Process.Start(app))
            {
                if(process==null) throw new IOException("Unable to start the application.");
            }
            return 0;
        }
        catch(Exception ex)
        {
            if(verify) { Console.Error.WriteLine(ex.ToString()); return 1; }
            MessageBox.Show("Could not start InstaVPN.\r\n"+ex.Message+
                "\r\n\r\nClose any other copy and retry. Keep the user-data folder intact.",
                "InstaVPN",MessageBoxButtons.OK,MessageBoxIcon.Error);
            return 1;
        }
    }
}
