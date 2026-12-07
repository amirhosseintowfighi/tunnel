// rea decompile_all
// name: main.readTCPCongestion
// address: 0x6e4f60
// body: available
// range: 0x6e4f60-0x6e509e inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_readTCPCongestion(uintptr fd,string ~r0,error ~r1)

{
  dword dVar1;
  undefined8 *extraout_RAX;
  uintptr extraout_RAX_00;
  uint64 val;
  uint n;
  void *x;
  undefined1 *unaff_RBP;
  undefined1 *puVar2;
  void *~r0_00;
  uintptr in_R10;
  uintptr extraout_R10;
  uintptr in_R11;
  uintptr extraout_R11;
  int unaff_R14;
  int in_FS_OFFSET;
  undefined4 in_XMM15_Da;
  undefined4 in_XMM15_Db;
  undefined4 in_XMM15_Dc;
  undefined4 in_XMM15_Dd;
  uint8 value [16];
  uint32 size;
  
  do {
                    /* Unresolved local var: syscall.Errno errno@[???]
                       Unresolved local var: []uint8 data@[???] */
    puVar2 = unaff_RBP;
    if (*(undefined1 **)(unaff_R14 + 0x10) < register0x00000020) {
      puVar2 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
      *(undefined4 *)((int)register0x00000020 + -0x30) = in_XMM15_Da;
      *(undefined4 *)((int)register0x00000020 + -0x2c) = in_XMM15_Db;
      *(undefined4 *)((int)register0x00000020 + -0x28) = in_XMM15_Dc;
      *(undefined4 *)((int)register0x00000020 + -0x24) = in_XMM15_Dd;
      *(undefined4 *)((int)register0x00000020 + -0x20) = 0x10;
      *(undefined1 **)((int)register0x00000020 + -0x10) =
           (undefined1 *)((int)register0x00000020 + -0x30);
      *(undefined1 **)((int)register0x00000020 + -0x18) =
           (undefined1 *)((int)register0x00000020 + -0x20);
      *(undefined8 *)((int)register0x00000020 + -0x70) = 0x6e4fb6;
      syscall_Syscall6(0x37,fd,6,0xd,*(uintptr *)((int)register0x00000020 + -0x10),
                       (uintptr)((int)register0x00000020 + -0x20),0,in_R10,in_R11,
                       *(syscall_Errno *)((int)register0x00000020 + -0x68));
      if (val != 0) {
        *(undefined8 *)((int)register0x00000020 + -0x70) = 0x6e5071;
        runtime_convT64(val,x);
        return;
      }
      dVar1 = *(dword *)((int)register0x00000020 + -0x20);
      if ((dVar1 == 0) || (0x10 < dVar1)) {
        *(undefined8 *)((int)register0x00000020 + -0x70) = 0x6e4fe5;
        runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_00);
        extraout_RAX[1] = 0x26;
        *extraout_RAX = &DAT_0076b07e;
        return;
      }
      *(dword *)((int)register0x00000020 + -0x1c) = dVar1;
      *(undefined1 **)((int)register0x00000020 + -0x68) =
           (undefined1 *)((int)register0x00000020 + -0x30);
      *(uint *)((int)register0x00000020 + -0x60) = (uint)dVar1;
      *(undefined8 *)((int)register0x00000020 + -0x58) = 0x10;
      *(undefined1 *)((int)register0x00000020 + -0x50) = 0;
      *(undefined8 *)((int)register0x00000020 + -0x70) = 0x6e5030;
      internal_bytealg_IndexByte();
      in_XMM15_Da = 0;
      in_XMM15_Db = 0;
      in_XMM15_Dc = 0;
      in_XMM15_Dd = 0;
      unaff_R14 = *(int *)(in_FS_OFFSET + -8);
      n = *(uint *)((int)register0x00000020 + -0x48);
                    /* Unresolved local var: int end@[???] */
      if ((int)n < 0) {
        n = (uint)*(dword *)((int)register0x00000020 + -0x1c);
LAB_006e5053:
        *(undefined8 *)((int)register0x00000020 + -0x70) = 0x6e505f;
        runtime_slicebytetostring
                  ((runtime_tmpBuf *)0x0,(uint8 *)((int)register0x00000020 + -0x30),n,
                   *(string *)((int)register0x00000020 + -0x68));
        return;
      }
      if (n < 0x11) goto LAB_006e5053;
      *(undefined8 *)((int)register0x00000020 + -0x70) = 0x6e508a;
      runtime_panicBounds();
      register0x00000020 = (BADSPACEBASE *)((int)register0x00000020 + -0x68);
      fd = extraout_RAX_00;
    }
    *(uintptr *)((int)register0x00000020 + 8) = fd;
    *(undefined8 *)((int)register0x00000020 + -8) = 0x6e5095;
    runtime_morestack_noctxt();
    fd = *(uintptr *)((int)register0x00000020 + 8);
    unaff_RBP = puVar2;
    in_R10 = extraout_R10;
    in_R11 = extraout_R11;
  } while( true );
}

