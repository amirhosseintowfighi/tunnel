// rea decompile_all
// name: main.readAvailableTCPCongestion
// address: 0x6e4dc0
// body: available
// range: 0x6e4dc0-0x6e4f11 inclusive
// range: 0x6e4f36-0x6e4f44 inclusive
// non_contiguous: true
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Variable defined which should be unmapped: ~r1_local */

void main_readAvailableTCPCongestion(__uint8 ~r0,error ~r1)

{
  __uint8 ~r0_00;
  error ~r1_00;
  undefined8 extraout_RAX;
  undefined8 *extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  undefined8 *puVar1;
  int extraout_RBX;
  void *~r0_01;
  undefined8 *extraout_R11;
  int unaff_R14;
  internal_abi_ITab *in_XMM15_Qa;
  void *in_XMM15_Qb;
  undefined1 uStack0000000000000000;
  string in_stack_ffffffffffffff88;
  error in_stack_ffffffffffffff98;
  undefined7 in_stack_ffffffffffffffa8;
  undefined1 uVar2;
  error ~r1_local;
  __uint8 ~r0_local;
  code *local_20 [2];
  code **local_10;
  
                    /* Unresolved local var: os.File * f@[???]
                       Unresolved local var: error err@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  os_OpenFile(in_stack_ffffffffffffff88,0x770b6e,0x33,(os_File *)0x0,in_stack_ffffffffffffff98);
  if (extraout_RBX != 0) {
    return;
  }
  local_20[0] = main_readAvailableTCPCongestion_deferwrap1;
  local_10 = local_20;
  uVar2 = 1;
  runtime_mallocgcSmallScanNoHeaderSC3(0x18,(internal_abi_Type *)&DAT_00aa1c18,true,~r0_01);
  *extraout_RAX_00 = &PTR_DAT_00ad1078;
  puVar1 = extraout_RAX_00;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier1();
    *extraout_R11 = extraout_RAX;
    puVar1 = extraout_RAX_01;
  }
  puVar1[1] = extraout_RAX;
  puVar1[2] = 0x1001;
  ~r0_00.cap._0_7_ = in_stack_ffffffffffffffa8;
  ~r0_00.array = (uint8 *)in_stack_ffffffffffffff98.tab;
  ~r0_00.len = (int)in_stack_ffffffffffffff98.data;
  ~r0_00.cap._7_1_ = uVar2;
  ~r1_00.data = in_XMM15_Qb;
  ~r1_00.tab = in_XMM15_Qa;
  io_ReadAll((io_Reader)in_stack_ffffffffffffff88,~r0_00,~r1_00);
  (**local_10)();
  return;
}

