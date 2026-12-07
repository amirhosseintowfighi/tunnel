// rea decompile_all
// name: main.startCPUProfile
// address: 0x6d2640
// body: available
// range: 0x6d2640-0x6d27e6 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_startCPUProfile(string path,func__ **~r0,error ~r1)

{
  undefined8 *extraout_RAX;
  int extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  undefined8 *extraout_RAX_02;
  undefined8 *extraout_RAX_03;
  undefined8 *puVar1;
  undefined8 *extraout_RAX_04;
  undefined8 *extraout_RAX_05;
  int in_RBX;
  int extraout_RBX;
  void *in_RDI;
  void *~r0_00;
  void *~r0_01;
  void *extraout_RDI;
  void *~r0_02;
  void *extraout_RDI_00;
  undefined8 *extraout_R11;
  int unaff_R14;
  undefined1 uStack0000000000000000;
  string in_stack_ffffffffffffffd0;
  error in_stack_ffffffffffffffe0;
  
                    /* Unresolved local var: os.File * f@[???]
                       Unresolved local var: error err@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
    in_RDI = extraout_RDI_00;
  }
  if (in_RBX == 0) {
    return;
  }
  if (*(char *)~r0 != '/') {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,in_RDI);
    extraout_RAX_05[1] = 0x1e;
    *extraout_RAX_05 = &DAT_00766292;
    return;
  }
  os_OpenFile(in_stack_ffffffffffffffd0,(int)~r0,(io_fs_FileMode)in_RBX,(os_File *)0xc1,
              in_stack_ffffffffffffffe0);
  if (extraout_RBX != 0) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_00);
    extraout_RAX_04[1] = 0x21;
    *extraout_RAX_04 = &DAT_00767f8d;
    return;
  }
  runtime_pprof_StartCPUProfile((io_Writer)in_stack_ffffffffffffffd0,in_stack_ffffffffffffffe0);
  if (extraout_RAX_00 == 0) {
    runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a99e18,true,~r0_01);
    *extraout_RAX_02 = main_startCPUProfile_func2;
    puVar1 = extraout_RAX_02;
    if (runtime_writeBarrier._0_4_ != 0) {
      runtime_gcWriteBarrier1();
      *extraout_R11 = extraout_RAX;
      puVar1 = extraout_RAX_03;
    }
    puVar1[1] = extraout_RAX;
    return;
  }
  ~r0_02 = ~r0_01;
  if (extraout_RAX != (undefined8 *)0x0) {
    os___file__close((os_file *)*extraout_RAX,(error)in_stack_ffffffffffffffd0);
    ~r0_02 = extraout_RDI;
  }
  runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a95380,true,~r0_02);
  extraout_RAX_01[1] = 0x18;
  *extraout_RAX_01 = &DAT_00762d02;
  return;
}

