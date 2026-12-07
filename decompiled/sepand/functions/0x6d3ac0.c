// rea decompile_all
// name: main.TunConfig.greeting
// address: 0x6d3ac0
// body: available
// range: 0x6d3ac0-0x6d3d51 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main_TunConfig_greeting(main_TunConfig c,int slot,__uint8 ~r0,__uint8 ~r1)

{
  undefined1 uVar1;
  undefined8 *oldPtr;
  undefined8 *extraout_RAX;
  undefined8 *oldPtr_00;
  undefined8 *extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  undefined8 *oldPtr_01;
  undefined8 *extraout_RAX_02;
  undefined8 *oldPtr_02;
  undefined8 *extraout_RAX_03;
  undefined8 *puVar2;
  undefined8 *oldPtr_03;
  undefined8 *extraout_RAX_04;
  uint oldCap;
  uint oldCap_00;
  uint oldCap_01;
  void *in_RDI;
  void *~r0_00;
  void *extraout_RDI;
  int unaff_R14;
  undefined1 uStack0000000000000000;
  runtime_slice in_stack_ffffffffffffff88;
  int ready_cap;
  int ready_cap_1;
  uint8 *ready_ptr;
  uint8 *ready_ptr_1;
  
                    /* Unresolved local var: []uint8 ready@[???] */
  while (&uStack0000000000000000 <= *(undefined1 **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
    in_RDI = extraout_RDI;
  }
  if (0 < c.Connections) {
                    /* Unresolved local var: []uint8 ready@[???] */
    runtime_mallocgcTinySC2(8,(internal_abi_Type *)&DAT_00a60168,true,in_RDI);
    *oldPtr = 0xa3450494e555406;
    runtime_growslice(oldPtr,9,8,1,(internal_abi_Type *)&DAT_00a8a798,in_stack_ffffffffffffff88);
    *(char *)(extraout_RAX + 1) = (char)c.Connections;
    runtime_growslice((void *)0x0,9,0,9,(internal_abi_Type *)&DAT_00a8a798,in_stack_ffffffffffffff88
                     );
    uVar1 = *(undefined1 *)(extraout_RAX + 1);
    *oldPtr_00 = *extraout_RAX;
    *(undefined1 *)(oldPtr_00 + 1) = uVar1;
    puVar2 = oldPtr_00;
    if (oldCap < 10) {
      runtime_growslice(oldPtr_00,10,oldCap,1,(internal_abi_Type *)&DAT_00a8a798,
                        in_stack_ffffffffffffff88);
      puVar2 = extraout_RAX_00;
    }
    *(char *)((int)puVar2 + 9) = (char)slot;
    return;
  }
  runtime_mallocgcTinySC2(8,(internal_abi_Type *)&DAT_00a60168,true,in_RDI);
  *extraout_RAX_01 = 0xa3450494e555404;
  if (c.BulkCarriers == 0) {
    c.BulkCarriers = 1;
  }
  if (c.BulkCarriers == 2) {
    runtime_mallocgcTinySC2(8,(internal_abi_Type *)&DAT_00a60168,true,~r0_00);
    *oldPtr_01 = 0xa3450494e555405;
    runtime_growslice(oldPtr_01,9,8,1,(internal_abi_Type *)&DAT_00a8a798,in_stack_ffffffffffffff88);
    *(undefined1 *)(extraout_RAX_02 + 1) = 2;
    runtime_growslice((void *)0x0,9,0,9,(internal_abi_Type *)&DAT_00a8a798,in_stack_ffffffffffffff88
                     );
    uVar1 = *(undefined1 *)(extraout_RAX_02 + 1);
    *oldPtr_02 = *extraout_RAX_02;
    *(undefined1 *)(oldPtr_02 + 1) = uVar1;
    puVar2 = oldPtr_02;
    if (oldCap_00 < 0xb) {
      runtime_growslice(oldPtr_02,0xb,oldCap_00,2,(internal_abi_Type *)&DAT_00a8a798,
                        in_stack_ffffffffffffff88);
      puVar2 = extraout_RAX_03;
    }
    *(bool *)((int)puVar2 + 9) = slot == 1;
    *(bool *)((int)puVar2 + 10) = slot == 2;
    return;
  }
  runtime_growslice((void *)0x0,8,0,8,(internal_abi_Type *)&DAT_00a8a798,in_stack_ffffffffffffff88);
  *oldPtr_03 = *extraout_RAX_01;
  puVar2 = oldPtr_03;
  if (oldCap_01 < 9) {
    runtime_growslice(oldPtr_03,9,oldCap_01,1,(internal_abi_Type *)&DAT_00a8a798,
                      in_stack_ffffffffffffff88);
    puVar2 = extraout_RAX_04;
  }
  *(char *)(puVar2 + 1) = (char)slot;
  return;
}

