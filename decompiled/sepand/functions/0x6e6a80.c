// rea decompile_all
// name: main.configureTCPCongestion.func2.1
// address: 0x6e6a80
// body: available
// range: 0x6e6a80-0x6e6afe inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_configureTCPCongestion_func2_1(uintptr fd)

{
  string ~r0;
  error ~r1;
  internal_abi_InterfaceType *extraout_RAX;
  internal_abi_InterfaceType *extraout_RAX_00;
  internal_abi_InterfaceType *piVar1;
  undefined8 extraout_RCX;
  undefined8 extraout_RCX_00;
  undefined8 uVar2;
  int unaff_RDX;
  internal_abi_Type *extraout_RBX;
  undefined8 extraout_RBX_00;
  void *unaff_RBP;
  undefined8 *extraout_RSI;
  undefined8 *puVar3;
  undefined8 extraout_RDI;
  undefined8 extraout_RDI_00;
  undefined8 uVar4;
  undefined8 extraout_R8;
  undefined8 *extraout_R11;
  int unaff_R14;
  undefined1 uStack0000000000000000;
  uint8 *in_stack_ffffffffffffffe0;
  internal_abi_ITab *piVar5;
  
                    /* Unresolved local var: string * &actual@[???]
                       Unresolved local var: error * &getErr@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack();
  }
  piVar5 = *(internal_abi_ITab **)(unaff_RDX + 8);
  puVar3 = *(undefined8 **)(unaff_RDX + 0x10);
  ~r0.len = (int)puVar3;
  ~r0.str = in_stack_ffffffffffffffe0;
  ~r1.data = unaff_RBP;
  ~r1.tab = piVar5;
  main_readTCPCongestion(fd,~r0,~r1);
  piVar5->Type = extraout_RBX;
  if (runtime_writeBarrier._0_4_ == 0) {
    piVar1 = extraout_RAX;
    uVar2 = extraout_RCX;
    uVar4 = extraout_RDI;
  }
  else {
    runtime_gcWriteBarrier4();
    *extraout_R11 = extraout_RAX_00;
    extraout_R11[1] = extraout_RBX_00;
    extraout_R11[2] = extraout_RDI_00;
    extraout_R11[3] = extraout_R8;
    piVar1 = extraout_RAX_00;
    uVar2 = extraout_RCX_00;
    puVar3 = extraout_RSI;
    uVar4 = extraout_RDI_00;
  }
  piVar5->Inter = piVar1;
  *puVar3 = uVar2;
  puVar3[1] = uVar4;
  return;
}

