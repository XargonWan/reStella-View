using System;
using System.Collections;
using System.Collections.Generic;

namespace System.Windows.Forms
{
    public class ContextMenuStrip { }
    public enum MessageBoxButtons { OK, YesNo }
    public enum MessageBoxIcon { Error, Warning, Information, Exclamation }
    public enum DialogResult { OK, Cancel, Yes, No }
    public static class MessageBox
    {
        public static DialogResult Show(string t, string c = "", MessageBoxButtons b = MessageBoxButtons.OK, MessageBoxIcon i = MessageBoxIcon.Information)
        { Console.Error.WriteLine("[SatellaWave dialog] " + c + ": " + t); return b == MessageBoxButtons.YesNo ? DialogResult.Yes : DialogResult.OK; }
    }
    public static class Application
    {
        public static void EnableVisualStyles() { }
        public static void SetCompatibleTextRenderingDefault(bool b) { }
        public static void Run(object o) { }
    }
    public class TreeNodeCollection : IEnumerable<TreeNode>, IEnumerable
    {
        private readonly List<TreeNode> l = new List<TreeNode>();
        private readonly TreeNode owner;
        public TreeNodeCollection(TreeNode o) { owner = o; }
        public int Count { get { return l.Count; } }
        public TreeNode this[int i] { get { return l[i]; } }
        public TreeNode Add(TreeNode n) { n.Parent = owner; l.Add(n); return n; }
        public TreeNode Add(string t) { return Add(new TreeNode(t)); }
        public void Clear() { l.Clear(); }
        public int IndexOf(TreeNode n) { return l.IndexOf(n); }
        public void Insert(int i, TreeNode n) { n.Parent = owner; l.Insert(i, n); }
        public IEnumerator<TreeNode> GetEnumerator() { return l.GetEnumerator(); }
        IEnumerator IEnumerable.GetEnumerator() { return l.GetEnumerator(); }
    }
    public class TreeNode
    {
        public string Text; public string Name;
        public object Tag;
        public TreeNode Parent;
        public ContextMenuStrip ContextMenuStrip;
        public TreeNodeCollection Nodes;
        public TreeNode() { Nodes = new TreeNodeCollection(this); }
        public TreeNode(string t) : this() { Text = t; }
        public void Expand() { }
        public void ExpandAll() { }
    }
    public class TreeView
    {
        public TreeNodeCollection Nodes = new TreeNodeCollection(null);
        public TreeNode SelectedNode;
    }
    public class MainWindow
    {
        public TreeView treeViewChn = new TreeView();
        public ContextMenuStrip contextMenuStripChannelMenu = new ContextMenuStrip();
        public ContextMenuStrip contextMenuStripDirectoryMenu = new ContextMenuStrip();
        public ContextMenuStrip contextMenuStripEventPlazaMenu = new ContextMenuStrip();
        public ContextMenuStrip contextMenuStripEventScriptMenu = new ContextMenuStrip();
        public ContextMenuStrip contextMenuStripFileMenu = new ContextMenuStrip();
        public ContextMenuStrip contextMenuStripFolderMenu = new ContextMenuStrip();
        public void setTitle(string s) { }
    }
}
namespace SatellaWave
{
    public class MainWindow : System.Windows.Forms.MainWindow { public MainWindow() { } public MainWindow(string[] a) { } }
    public class ResourceAccess
    {
        public static byte[] latestBSXUpdatePatchData = new byte[] { 0x00 };
    }
}
namespace SwHarness
{
    public static class Entry
    {
        // usage: SwHarness <repo.xml> <outdir> [exportID]   export BSX*.bin
        //        SwHarness <repo.xml> <saved.xml>           load and save again (SatellaWave's own XML writer)
        public static int Main(string[] a)
        {
            System.Text.Encoding.RegisterProvider(System.Text.CodePagesEncodingProvider.Instance);
            SatellaWave.Program.mainWindow = new SatellaWave.MainWindow();
            SatellaWave.Program.LoadBSXRepository(a[0]);
            if (SatellaWave.Program.mainWindow.treeViewChn.Nodes.Count == 0) return 2;   // load rejected (dialog on stderr)
            if (a[1].EndsWith(".xml"))
            {
                SatellaWave.Program.SaveBSXRepository(a[1]);
                return 0;
            }
            System.IO.Directory.CreateDirectory(a[1]);
            if (a.Length > 2) SatellaWave.Program.lastExportID = byte.Parse(a[2]);
            SatellaWave.Program.ExportBSX(a[1]);
            return 0;
        }
    }
}
