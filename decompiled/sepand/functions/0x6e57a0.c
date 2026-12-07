// rea decompile_all
// name: main.writeTun.func1
// address: 0x6e57a0
// body: available
// range: 0x6e57a0-0x6e588f inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_writeTun_func1(uintptr fd)

{
  undefined8 *puVar1;
  int n;
  undefined8 *puVar2;
  error err;
  char extraout_AL;
  undefined8 extraout_RAX;
  void *extraout_RCX;
  void *extraout_RCX_00;
  void *y;
  int unaff_RDX;
  undefined **extraout_RBX;
  undefined **extraout_RBX_00;
  undefined **ppuVar3;
  undefined8 *extraout_RSI;
  undefined8 *puVar4;
  undefined8 extraout_RDI;
  undefined8 extraout_RDI_00;
  undefined8 uVar5;
  void *pvVar6;
  undefined8 *extraout_R11;
  int unaff_R14;
  undefined1 uStack0000000000000000;
  uintptr uStack0000000000000008;
  __uint8 in_stack_ffffffffffffffa8;
  internal_abi_ITab *in_stack_ffffffffffffffc0;
  int packet_len;
  int packet_cap;
  uint8 *packet_ptr;
  
  uStack0000000000000008 = fd;
                    /* Unresolved local var: int * &n@[???]
                       Unresolved local var: error * &writeErr@[???]
                       Unresolved local var: []uint8 packet@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack();
  }
                    /* Unresolved local var: int retry@[???] */
  puVar1 = *(undefined8 **)(unaff_RDX + 0x10);
  n = *(int *)(unaff_RDX + 0x18);
  puVar2 = *(undefined8 **)(unaff_RDX + 8);
  pvVar6 = (void *)0x0;
  while( true ) {
    if (7 < (int)pvVar6) {
      return;
    }
    err.data = pvVar6;
    err.tab = in_stack_ffffffffffffffc0;
    syscall_write(uStack0000000000000008,in_stack_ffffffffffffffa8,n,err);
    *puVar2 = extraout_RAX;
    *puVar1 = extraout_RBX;
    y = extraout_RCX;
    ppuVar3 = extraout_RBX;
    puVar4 = puVar1;
    uVar5 = extraout_RDI;
    if (runtime_writeBarrier._0_4_ != 0) {
      runtime_gcWriteBarrier2();
      *extraout_R11 = extraout_RCX_00;
      extraout_R11[1] = extraout_RDI_00;
      y = extraout_RCX_00;
      ppuVar3 = extraout_RBX_00;
      puVar4 = extraout_RSI;
      uVar5 = extraout_RDI_00;
    }
    puVar4[1] = y;
    if (ppuVar3 != &PTR_DAT_00ad1058) break;
    runtime_ifaceeq((internal_abi_ITab *)&PTR_DAT_00ad1058,&DAT_0077d8e0,y,SUB81(uVar5,0));
    if (extraout_AL == '\0') {
      return;
    }
    pvVar6 = (void *)((int)pvVar6 + 1);
  }
  return;
}

