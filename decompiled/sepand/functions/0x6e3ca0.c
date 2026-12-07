// rea decompile_all
// name: main.priorityConnectionContext
// address: 0x6e3ca0
// body: available
// range: 0x6e3ca0-0x6e3dbd inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_priorityConnectionContext(context_Context ctx,net_Conn conn,context_Context ~r0)

{
  int extraout_RAX;
  int extraout_RAX_00;
  int iVar1;
  undefined **in_RCX;
  int extraout_RCX;
  internal_abi_ITab *unaff_RBP;
  int *in_RDI;
  int *extraout_R9;
  int *piVar2;
  undefined **extraout_R10;
  undefined **ppuVar3;
  int *extraout_R11;
  int iVar4;
  int unaff_R14;
  context_Context ~r0_00;
  undefined1 uStack0000000000000000;
  context_Context in_stack_ffffffffffffffc8;
  interface___ in_stack_ffffffffffffffd8;
  interface___ in_stack_ffffffffffffffe8;
  
                    /* Unresolved local var: main.priorityConnection * state@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
                    /* Unresolved local var: crypto/tls.Conn * tlsConn@[???] */
  runtime_mallocgcSmallScanNoHeaderSC6(0x38,(internal_abi_Type *)&DAT_00abed90,true,in_RDI);
  *(undefined8 *)(extraout_RAX + 0x28) = 0xffffffffffffffff;
                    /* Unresolved local var: main.countedConn * counted@[???] */
  if (((in_RCX == &PTR_DAT_00ad49a0) && ((undefined **)*in_RDI == &PTR_DAT_00ad49f8)) &&
     (piVar2 = (int *)in_RDI[1], (undefined **)*piVar2 == &PTR_DAT_00ad4948)) {
    iVar4 = piVar2[1];
    *(undefined ***)(extraout_RAX + 8) = &PTR_DAT_00ad49f8;
    ppuVar3 = &PTR_DAT_00ad4948;
    iVar1 = extraout_RAX;
    if (runtime_writeBarrier._0_4_ != 0) {
      runtime_gcWriteBarrier2();
      *extraout_R11 = (int)extraout_R9;
      extraout_R11[1] = extraout_RCX;
      iVar1 = extraout_RAX_00;
      piVar2 = extraout_R9;
      ppuVar3 = extraout_R10;
      iVar4 = extraout_RCX;
    }
    *(int **)(iVar1 + 0x10) = piVar2;
    *(undefined ***)(iVar1 + 0x18) = ppuVar3;
    *(int *)(iVar1 + 0x20) = iVar4;
  }
  ~r0_00.data = _uStack0000000000000000;
  ~r0_00.tab = unaff_RBP;
  context_WithValue(in_stack_ffffffffffffffc8,in_stack_ffffffffffffffd8,in_stack_ffffffffffffffe8,
                    ~r0_00);
  return;
}

