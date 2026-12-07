// rea decompile_all
// name: main.(*NativeServer).ServeHTTP.func2
// address: 0x6e64c0
// body: available
// range: 0x6e64c0-0x6e65a9 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* WARNING: Unknown calling convention -- yet parameter storage is locked */

void main___NativeServer__ServeHTTP_func2(void)

{
  int iVar1;
  undefined8 uVar2;
  undefined8 uVar3;
  undefined8 uVar4;
  runtime_hchan *c;
  undefined8 *extraout_RAX;
  undefined8 *extraout_RAX_00;
  undefined8 *puVar5;
  int unaff_RDX;
  void *in_RDI;
  void *extraout_RDI;
  undefined8 *extraout_R11;
  int unaff_R14;
  undefined1 uStack0000000000000000;
  uintptr ctx_itab;
  uint8 *ctx_data;
  undefined1 local_20 [16];
  undefined8 local_10;
  
                    /* Unresolved local var: main.deadlineWriter * &writer@[???]
                       Unresolved local var: chan_error done@[???]
                       Unresolved local var: main.NativeServer * n@[???]
                       Unresolved local var: int lane@[???]
                       Unresolved local var: context.Context ctx@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack();
    in_RDI = extraout_RDI;
  }
  local_10 = *(undefined8 *)(unaff_RDX + 0x30);
  iVar1 = *(int *)(unaff_RDX + 0x10);
  uVar2 = *(undefined8 *)(unaff_RDX + 0x18);
  uVar3 = *(undefined8 *)(unaff_RDX + 0x20);
  uVar4 = *(undefined8 *)(unaff_RDX + 0x28);
  c = *(runtime_hchan **)(unaff_RDX + 8);
  runtime_mallocgcSmallScanNoHeaderSC2(0x10,(internal_abi_Type *)&DAT_00a99b18,true,in_RDI);
  *extraout_RAX = main___deadlineWriter__Flush_fm;
  puVar5 = extraout_RAX;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier1();
    *extraout_R11 = local_10;
    puVar5 = extraout_RAX_00;
  }
  puVar5[1] = local_10;
  local_20 = (**(code **)(*(int *)(iVar1 + 0x1b0) + 0x38))
                       (*(undefined8 *)(iVar1 + 0x1b8),uVar2,uVar3,uVar4,&PTR_DAT_00ad10d8,local_10,
                        puVar5);
  runtime_chansend1(c,local_20);
  return;
}

